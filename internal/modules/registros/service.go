package registros

import (
	"context"
	"fmt"
	"math"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"gestor-api/internal/events"
	"gestor-api/internal/httpx"
)

var timeNow = time.Now

const (
	maxTitulo = 200
	maxTexto  = 5000
)

type Service struct {
	repo  *Repository
	bus   *events.Bus
	cache cacheDefs
}

func NewService(repo *Repository, bus *events.Bus) *Service {
	return &Service{repo: repo, bus: bus}
}

// -------------------------------------------------
// Tela do plugin
// -------------------------------------------------

func (s *Service) Tela(ctx context.Context, projetoID uint64, slug string) (*Tela, error) {
	d, pluginID, err := s.plugin(ctx, projetoID, slug, false)
	if err != nil {
		return nil, err
	}

	lista, err := s.repo.ListarDoPlugin(ctx, projetoID, pluginID)
	if err != nil {
		return nil, err
	}

	t := &Tela{
		Plugin:       d.plugins[slug],
		Tipos:        make([]Tipo, 0, 3),
		Indicadores:  make([]Indicador, 0, 3),
		Registros:    make([]Registro, 0, len(lista)),
		Relacionados: []Relacionado{},
		Avisa:        d.eventosPlug[pluginID],
		Escuta:       d.escutaPlugin[pluginID],
	}
	if t.Avisa == nil {
		t.Avisa = []EventoDef{}
	}
	if t.Escuta == nil {
		t.Escuta = []Escuta{}
	}

	for _, tp := range d.tiposDoPlug[pluginID] {
		t.Tipos = append(t.Tipos, *tp)
	}

	for _, x := range lista {
		s.montar(d, x)
		t.Registros = append(t.Registros, *x)
	}

	for _, def := range d.indicadores[pluginID] {
		v, err := s.repo.Indicador(ctx, projetoID, def)
		if err != nil {
			return nil, err
		}
		t.Indicadores = append(t.Indicadores, Indicador{Slug: def.Slug, Nome: def.Nome, Formato: def.Formato, Valor: arredondar(v)})
	}

	rel, err := s.repo.Relacionados(ctx, projetoID, pluginID)
	if err != nil {
		return nil, err
	}
	for _, l := range rel {
		t.Relacionados = append(t.Relacionados, Relacionado{PluginInfo: d.plugins[l.Slug], Tipo: l.Tipo, Pct: l.Pct, Ligado: l.Ativo})
	}

	return t, nil
}

func arredondar(v float64) float64 { return math.Round(v*100) / 100 }

// Registros que aguardam a pessoa aceitar ou dispensar (todos os plugins do projeto).
func (s *Service) Pendentes(ctx context.Context, projetoID uint64) ([]Pendente, error) {
	ok, err := s.repo.ProjetoExiste(ctx, projetoID)
	if err != nil {
		return nil, err
	}
	if !ok {
		return nil, httpx.NaoEncontrado("projeto")
	}

	d, err := s.defs(ctx)
	if err != nil {
		return nil, err
	}

	lista, err := s.repo.Pendentes(ctx, projetoID)
	if err != nil {
		return nil, err
	}

	out := make([]Pendente, 0, len(lista))
	for _, x := range lista {
		s.montar(d, x)
		p := d.plugins[x.Plugin]
		nomeTipo := ""
		if tp := d.tipos[x.tipoID]; tp != nil {
			nomeTipo = tp.Nome
		}
		motivo := "Sugerido para você"
		if x.Status == StatusPrevisto {
			motivo = "Valor previsto: confirme para valer"
		}
		out = append(out, Pendente{Registro: *x, PluginNome: p.Nome, PluginCor: p.Cor, PluginIcone: p.Icone, TipoNome: nomeTipo, Motivo: motivo})
	}
	return out, nil
}

// Devolve as definições e o id do plugin; exige o plugin ligado ao projeto quando exigeLigado.
func (s *Service) plugin(ctx context.Context, projetoID uint64, slug string, exigeLigado bool) (*defs, uint64, error) {
	d, err := s.defs(ctx)
	if err != nil {
		return nil, 0, err
	}

	pluginID, ok := d.pluginID[slug]
	if !ok {
		return nil, 0, httpx.NaoEncontrado("plugin")
	}

	existe, err := s.repo.ProjetoExiste(ctx, projetoID)
	if err != nil {
		return nil, 0, err
	}
	if !existe {
		return nil, 0, httpx.NaoEncontrado("projeto")
	}

	if exigeLigado {
		ligado, err := s.repo.PluginLigado(ctx, projetoID, pluginID)
		if err != nil {
			return nil, 0, err
		}
		if !ligado {
			return nil, 0, httpx.Conflito("ligue o plugin " + d.plugins[slug].Nome + " neste projeto antes de usar")
		}
	}

	return d, pluginID, nil
}

// Preenche Plugin, Tipo e Campos (mapa chave -> valor) a partir das colunas.
func (s *Service) montar(d *defs, x *Registro) {
	x.Plugin = d.pluginSlug[x.pluginID]

	tp := d.tipos[x.tipoID]
	x.Campos = map[string]any{}
	if tp == nil {
		return
	}
	x.Tipo = tp.Slug

	for _, c := range tp.Campos {
		switch c.Destino {
		case "valor":
			if x.Valor != nil {
				x.Campos[c.Chave] = *x.Valor
			}
		case "data":
			if x.DataRef != nil {
				x.Campos[c.Chave] = *x.DataRef
			}
		default:
			if v, ok := x.dados[c.Chave]; ok {
				x.Campos[c.Chave] = v
			}
		}
	}
}

// -------------------------------------------------
// Criar
// -------------------------------------------------

func (s *Service) Criar(ctx context.Context, projetoID uint64, slug string, in CriarInput) (*Registro, error) {
	d, pluginID, err := s.plugin(ctx, projetoID, slug, true)
	if err != nil {
		return nil, err
	}

	tp := d.tipo(slug, strings.TrimSpace(in.Tipo))
	if tp == nil {
		return nil, httpx.Invalido("tipo inválido para o plugin " + slug)
	}

	status := strings.TrimSpace(in.Status)
	if status == "" {
		status = tp.StatusPadrao
	}
	if !tp.permiteStatus(status) {
		return nil, httpx.Invalido("status inválido: " + status)
	}

	x := &Registro{
		ProjetoID: projetoID, Status: status,
		pluginID: pluginID, tipoID: tp.ID, dados: map[string]any{},
	}

	if in.PaiID != nil {
		if err := s.validarPai(ctx, d, projetoID, pluginID, tp, *in.PaiID); err != nil {
			return nil, err
		}
		x.PaiID = in.PaiID
	}

	if err := aplicarCampos(tp, x, in.Campos, true); err != nil {
		return nil, err
	}

	x.Titulo = strings.TrimSpace(in.Titulo)
	if x.Titulo == "" {
		x.Titulo = tituloPadrao(tp, in.Campos)
	}
	if err := validarTitulo(x.Titulo); err != nil {
		return nil, err
	}

	id, err := s.repo.Inserir(ctx, x)
	if err != nil {
		return nil, err
	}

	salvo, err := s.repo.Buscar(ctx, id)
	if err != nil {
		return nil, err
	}
	s.montar(d, salvo)

	s.emitir(ctx, d, salvo, "")
	return salvo, nil
}

func (s *Service) validarPai(ctx context.Context, d *defs, projetoID, pluginID uint64, tp *Tipo, paiID uint64) error {
	pai, err := s.repo.Buscar(ctx, paiID)
	if err != nil {
		return err
	}
	if pai == nil || pai.ProjetoID != projetoID || pai.pluginID != pluginID {
		return httpx.Invalido("registro pai não encontrado neste plugin")
	}
	if tp.paiID == 0 || pai.tipoID != tp.paiID {
		return httpx.Invalido("este tipo não fica dentro do registro pai informado")
	}
	return nil
}

func validarTitulo(t string) error {
	if t == "" {
		return httpx.Invalido("informe o título")
	}
	if utf8.RuneCountInString(t) > maxTitulo {
		return httpx.Invalido("o título pode ter no máximo 200 caracteres")
	}
	return nil
}

// Se o app não mandar título, usa o primeiro campo obrigatório de texto.
func tituloPadrao(tp *Tipo, campos map[string]any) string {
	for _, c := range tp.Campos {
		if !c.Obrigatorio {
			continue
		}
		if v, ok := campos[c.Chave].(string); ok && strings.TrimSpace(v) != "" {
			v = strings.TrimSpace(v)
			if utf8.RuneCountInString(v) > maxTitulo {
				v = string([]rune(v)[:maxTitulo])
			}
			return v
		}
	}
	return ""
}

// aplicarCampos valida os valores contra a definição e os distribui
// (coluna valor, coluna data_ref ou JSON). Em atualização parcial
// (completo=false) só mexe nas chaves enviadas; null apaga.
func aplicarCampos(tp *Tipo, x *Registro, enviados map[string]any, completo bool) error {
	for _, c := range tp.Campos {
		bruto, enviou := enviados[c.Chave]
		if !enviou && !completo {
			continue
		}

		v, vazio, err := converter(c, bruto)
		if err != nil {
			return err
		}

		if vazio {
			if c.Obrigatorio {
				// em atualização, só reclama se o campo vai ficar sem valor
				if completo || enviou {
					return httpx.Invalido("preencha: " + c.Rotulo)
				}
			}
			limpar(c, x)
			continue
		}

		switch c.Destino {
		case "valor":
			f := v.(float64)
			x.Valor = &f
		case "data":
			t := v.(string)
			x.DataRef = &t
		default:
			x.dados[c.Chave] = v
		}
	}

	// Em atualização parcial, campos obrigatórios que já estavam vazios continuam valendo.
	return nil
}

func limpar(c Campo, x *Registro) {
	switch c.Destino {
	case "valor":
		x.Valor = nil
	case "data":
		x.DataRef = nil
	default:
		delete(x.dados, c.Chave)
	}
}

// converter devolve o valor limpo (string, float64 ou bool) e se ele é "vazio".
func converter(c Campo, bruto any) (any, bool, error) {
	if bruto == nil {
		return nil, true, nil
	}

	switch c.Tipo {
	case "numero", "dinheiro":
		var f float64
		switch t := bruto.(type) {
		case float64:
			f = t
		case string:
			t = strings.TrimSpace(strings.ReplaceAll(t, ",", "."))
			if t == "" {
				return nil, true, nil
			}
			p, err := strconv.ParseFloat(t, 64)
			if err != nil {
				return nil, false, httpx.Invalido(c.Rotulo + ": informe um número")
			}
			f = p
		default:
			return nil, false, httpx.Invalido(c.Rotulo + ": informe um número")
		}
		if math.IsNaN(f) || math.IsInf(f, 0) || math.Abs(f) > 999999999999 {
			return nil, false, httpx.Invalido(c.Rotulo + ": número fora do limite")
		}
		return math.Round(f*100) / 100, false, nil

	case "booleano":
		b, ok := bruto.(bool)
		if !ok {
			return nil, false, httpx.Invalido(c.Rotulo + ": use verdadeiro ou falso")
		}
		return b, false, nil
	}

	str, ok := bruto.(string)
	if !ok {
		return nil, false, httpx.Invalido(c.Rotulo + ": texto inválido")
	}
	str = strings.TrimSpace(str)
	if str == "" {
		return nil, true, nil
	}
	if utf8.RuneCountInString(str) > maxTexto {
		return nil, false, httpx.Invalido(c.Rotulo + ": texto muito longo")
	}

	switch c.Tipo {
	case "data":
		if _, err := time.Parse("2006-01-02", str); err != nil {
			return nil, false, httpx.Invalido(c.Rotulo + ": use a data no formato AAAA-MM-DD")
		}
	case "selecao":
		for _, o := range c.Opcoes {
			if o == str {
				return str, false, nil
			}
		}
		return nil, false, httpx.Invalido(c.Rotulo + ": opção inválida")
	}
	return str, false, nil
}

// -------------------------------------------------
// Atualizar / aceitar / excluir
// -------------------------------------------------

func (s *Service) carregar(ctx context.Context, id uint64) (*defs, *Registro, *Tipo, error) {
	d, err := s.defs(ctx)
	if err != nil {
		return nil, nil, nil, err
	}

	x, err := s.repo.Buscar(ctx, id)
	if err != nil {
		return nil, nil, nil, err
	}
	if x == nil {
		return nil, nil, nil, httpx.NaoEncontrado("registro")
	}

	tp := d.tipos[x.tipoID]
	if tp == nil {
		return nil, nil, nil, fmt.Errorf("registro %d com tipo desconhecido", id)
	}
	return d, x, tp, nil
}

func (s *Service) Atualizar(ctx context.Context, id uint64, in AtualizarInput) (*Registro, error) {
	d, x, tp, err := s.carregar(ctx, id)
	if err != nil {
		return nil, err
	}

	anterior := x.Status

	if in.Titulo != nil {
		x.Titulo = strings.TrimSpace(*in.Titulo)
		if err := validarTitulo(x.Titulo); err != nil {
			return nil, err
		}
	}

	if in.Status != nil {
		st := strings.TrimSpace(*in.Status)
		if !tp.permiteStatus(st) {
			return nil, httpx.Invalido("status inválido: " + st)
		}
		x.Status = st
	}

	if len(in.Campos) > 0 {
		if err := aplicarCampos(tp, x, in.Campos, false); err != nil {
			return nil, err
		}
	}

	if err := s.repo.Atualizar(ctx, x); err != nil {
		return nil, err
	}

	salvo, err := s.repo.Buscar(ctx, id)
	if err != nil {
		return nil, err
	}
	s.montar(d, salvo)

	s.emitir(ctx, d, salvo, anterior)
	return salvo, nil
}

// A pessoa aceita o que um gatilho sugeriu: vira um registro normal.
func (s *Service) Aceitar(ctx context.Context, id uint64) (*Registro, error) {
	d, x, tp, err := s.carregar(ctx, id)
	if err != nil {
		return nil, err
	}
	if !statusPendente(x.Status) {
		return nil, httpx.Conflito("este registro já foi aceito")
	}

	anterior := x.Status
	x.Status = tp.StatusPadrao

	if err := s.repo.Atualizar(ctx, x); err != nil {
		return nil, err
	}

	salvo, err := s.repo.Buscar(ctx, id)
	if err != nil {
		return nil, err
	}
	s.montar(d, salvo)

	s.bus.Publish(ctx, events.Event{
		ProjetoID: salvo.ProjetoID, Tipo: "registro.aceito", Origem: salvo.Plugin, RegistroID: salvo.ID,
		Dados: dadosEvento(tp, salvo),
	})

	s.emitir(ctx, d, salvo, anterior)
	return salvo, nil
}

func (s *Service) Excluir(ctx context.Context, id uint64) error {
	d, x, tp, err := s.carregar(ctx, id)
	if err != nil {
		return err
	}

	ok, err := s.repo.Excluir(ctx, id)
	if err != nil {
		return err
	}
	if !ok {
		return httpx.NaoEncontrado("registro")
	}

	if statusPendente(x.Status) {
		s.montar(d, x)
		s.bus.Publish(ctx, events.Event{
			ProjetoID: x.ProjetoID, Tipo: "registro.dispensado", Origem: x.Plugin,
			Dados: dadosEvento(tp, x),
		})
	}
	return nil
}

// -------------------------------------------------
// Eventos do plugin
// -------------------------------------------------

func dadosEvento(tp *Tipo, x *Registro) map[string]any {
	dados := map[string]any{"tipo": tp.Slug, "status": x.Status}
	// Conteúdo privado (Inteligência Emocional) nunca sai do plugin: só o fato.
	if !tp.Privado {
		dados["titulo"] = x.Titulo
		if x.Valor != nil {
			dados["valor"] = *x.Valor
		}
	}
	return dados
}

// Publica os avisos que o plugin definiu para o registro. Só quando o
// registro "vale" (não é sugestão): sugestões não disparam nada em cadeia.
func (s *Service) emitir(ctx context.Context, d *defs, x *Registro, anterior string) {
	if statusPendente(x.Status) {
		return
	}

	tp := d.tipos[x.tipoID]
	if tp == nil {
		return
	}

	acabouDeValer := anterior == "" || statusPendente(anterior)

	for _, e := range d.eventosTipo[tp.ID] {
		disparar := false
		switch e.Quando {
		case "criado":
			disparar = acabouDeValer
		case "status":
			disparar = x.Status == e.StatusValor && x.Status != anterior
		}
		if !disparar || !condicaoOk(e, x) {
			continue
		}

		s.bus.Publish(ctx, events.Event{
			ProjetoID: x.ProjetoID, Tipo: e.Evento, Origem: x.Plugin, RegistroID: x.ID,
			Dados: dadosEvento(tp, x),
		})
	}
}

func condicaoOk(e EventoDef, x *Registro) bool {
	if e.ExigeCampo == "" {
		return true
	}

	// "valor" = a coluna de valor do registro, qualquer que seja o nome do campo
	if e.ExigeCampo == "valor" {
		return x.Valor != nil && *x.Valor > 0
	}

	v, ok := x.Campos[e.ExigeCampo]
	if !ok || v == nil {
		return false
	}

	if e.ExigeValor != "" {
		return fmt.Sprint(v) == e.ExigeValor
	}

	switch t := v.(type) {
	case float64:
		return t > 0
	case string:
		return strings.TrimSpace(t) != ""
	case bool:
		return t
	}
	return true
}
