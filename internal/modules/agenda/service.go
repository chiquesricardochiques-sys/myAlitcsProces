package agenda

import (
	"context"
	"database/sql"
	"strings"
	"time"

	"gestor-api/internal/horarios"
	"gestor-api/internal/httpx"
	"gestor-api/internal/modules/painel"
)

type Service struct {
	db    *sql.DB
	agora func() time.Time
}

func NewService(db *sql.DB) *Service { return &Service{db: db, agora: time.Now} }

func (s *Service) hoje() string { return s.agora().Format("2006-01-02") }

// ---------- semana ----------

func (s *Service) Semana(ctx context.Context, de, ate string) (*Semana, error) {
	hoje := s.hoje()
	if de == "" {
		de = hoje
	}
	if _, ok := horarios.Parse(de); !ok {
		return nil, httpx.Invalido("data inicial inválida")
	}
	if ate == "" {
		ate = horarios.SomaDias(de, 6)
	}
	a, _ := horarios.Parse(de)
	b, ok := horarios.Parse(ate)
	if !ok || b.Before(a) || b.Sub(a).Hours() > 24*31 {
		return nil, httpx.Invalido("o período deve ter de 1 a 32 dias")
	}

	itens, err := horarios.Carregar(ctx, s.db, de, ate)
	if err != nil {
		return nil, err
	}
	// tarefas dos projetos que têm só o dia (sem hora)
	itens = append(itens, s.tarefasDosProjetos(ctx, de, ate)...)

	total := horarios.MarcarConflitos(itens)
	horarios.Ordenar(itens)

	sem := &Semana{Hoje: hoje, De: de, Ate: ate, Dias: []Dia{}, Conflitos: total}
	idx := map[string]int{}
	for d := a; !d.After(b); d = d.AddDate(0, 0, 1) {
		k := horarios.Fmt(d)
		idx[k] = len(sem.Dias)
		sem.Dias = append(sem.Dias, Dia{Data: k, Itens: []horarios.Item{}})
	}
	for _, it := range itens {
		i, ok := idx[it.Data]
		if !ok {
			continue
		}
		sem.Dias[i].Itens = append(sem.Dias[i].Itens, it)
		if it.Conflito {
			sem.Dias[i].Conflitos++
		}
	}
	return sem, nil
}

// Tarefas e prazos dos projetos ainda abertos, só com o dia. Não derruba a agenda se falhar.
func (s *Service) tarefasDosProjetos(ctx context.Context, de, ate string) []horarios.Item {
	rows, err := s.db.QueryContext(ctx, `
		SELECT r.id, r.titulo, r.status, p.id, p.nome, DATE_FORMAT(r.data_ref, '%Y-%m-%d'), COALESCE(a.id, 0), COALESCE(a.titulo, '')
		FROM registros r
		JOIN projetos p     ON p.id = r.projeto_id AND p.status = 'ativo'
		JOIN plugin_tipos t ON t.id = r.tipo_id AND t.privado = 0
		LEFT JOIN ag_planos a ON a.projeto_id = p.id
		WHERE r.data_ref BETWEEN ? AND ?
		ORDER BY r.data_ref, r.id`, de, ate)
	if err != nil {
		return nil
	}
	defer rows.Close()
	var out []horarios.Item
	for rows.Next() {
		var id, pid, aid uint64
		var titulo, status, projeto, data, plano string
		if rows.Scan(&id, &titulo, &status, &pid, &projeto, &data, &aid, &plano) != nil {
			continue
		}
		if !painel.Aberto(status) {
			continue
		}
		out = append(out, horarios.Item{
			Origem: horarios.OrigemProjetos, ID: id, Titulo: titulo, Sub: projeto, Data: data,
			InicioMin: -1, ProjetoID: pid, PlanoID: aid, Plano: plano,
		})
	}
	return out
}

// ---------- conflitos ----------

func (s *Service) Conflitos(ctx context.Context, c horarios.Candidato) ([]horarios.Item, error) {
	if _, ok := horarios.Parse(c.Data); !ok {
		return nil, httpx.Invalido("data inválida (use AAAA-MM-DD)")
	}
	if c.InicioMin < 0 || c.InicioMin >= 24*60 || c.DuracaoMin < 5 || c.DuracaoMin > 24*60 || c.InicioMin+c.DuracaoMin > 24*60 {
		return nil, httpx.Invalido("horário inválido: precisa começar e terminar no mesmo dia")
	}
	l, err := horarios.Buscar(ctx, s.db, c)
	if l == nil {
		l = []horarios.Item{}
	}
	return l, err
}

// ---------- compromissos ----------

func valida(in *Entrada) error {
	in.Titulo = strings.TrimSpace(in.Titulo)
	in.Local = strings.TrimSpace(in.Local)
	in.Obs = strings.TrimSpace(in.Obs)
	if in.Titulo == "" || len(in.Titulo) > 160 {
		return httpx.Invalido("informe o título (até 160 letras)")
	}
	if len(in.Local) > 160 {
		return httpx.Invalido("local muito grande")
	}
	if in.Categoria == "" {
		in.Categoria = "outro"
	}
	if !Categorias[in.Categoria] {
		return httpx.Invalido("categoria inválida")
	}
	if _, ok := horarios.Parse(in.Data); !ok {
		return httpx.Invalido("data inválida (use AAAA-MM-DD)")
	}
	if in.Ate != "" {
		if _, ok := horarios.Parse(in.Ate); !ok {
			return httpx.Invalido("data final inválida")
		}
		if in.Ate < in.Data {
			return httpx.Invalido("a data final vem antes do início")
		}
	}
	if in.SemHora {
		in.InicioMin, in.DuracaoMin = 0, 30 // só o dia importa
	}
	if in.InicioMin < 0 || in.InicioMin >= 24*60 {
		return httpx.Invalido("início fora do dia")
	}
	if in.DuracaoMin < 5 || in.DuracaoMin > 24*60 || in.InicioMin+in.DuracaoMin > 24*60 {
		return httpx.Invalido("duração de 5 minutos até o fim do dia")
	}
	return validaRotina(in)
}

func (s *Service) checar(ctx context.Context, in Entrada, ignorarID uint64) error {
	if in.Forcar || in.SemHora {
		return nil
	}
	l, err := horarios.Buscar(ctx, s.db, horarios.Candidato{
		Data: in.Data, InicioMin: in.InicioMin, DuracaoMin: in.DuracaoMin, Regra: in.regra(),
		IgnorarOrigem: horarios.OrigemAgenda, IgnorarID: ignorarID,
	})
	if err != nil {
		return err
	}
	if len(l) > 0 {
		return horarios.ErroConflito(l)
	}
	return nil
}

func (s *Service) Criar(ctx context.Context, in Entrada) (uint64, error) {
	if err := s.preparar(ctx, &in, 0); err != nil {
		return 0, err
	}
	return s.inserir(ctx, in)
}

func (s *Service) Atualizar(ctx context.Context, id uint64, in Entrada) error {
	atual, err := s.Obter(ctx, id)
	if err != nil {
		return err
	}
	if in.Rotina == nil {
		manter(&in, atual)
	}
	if err := s.preparar(ctx, &in, id); err != nil {
		return err
	}
	if err := s.gravar(ctx, id, in); err != nil {
		return err
	}
	return s.levarMarcas(ctx, id, atual, in)
}

// Mudou de dia uma coisa que acontece uma vez só: o feito / não feito vai junto.
func (s *Service) levarMarcas(ctx context.Context, id uint64, atual *Compromisso, in Entrada) error {
	a, ok1 := horarios.Parse(atual.Data)
	b, ok2 := horarios.Parse(in.Data)
	dias := int(b.Sub(a).Hours() / 24)
	if !ok1 || !ok2 || atual.Repete || in.Repete || dias == 0 || (atual.Ate != "" && in.Ate != "" && in.Ate != horarios.SomaDias(atual.Ate, dias)) {
		return nil
	}
	ordem := "DESC" // um dia não pode passar por cima do outro
	if dias < 0 {
		ordem = "ASC"
	}
	_, err := s.db.ExecContext(ctx, `UPDATE ag_marcas SET data = data + INTERVAL ? DAY WHERE compromisso_id = ? ORDER BY data `+ordem, dias, id)
	return err
}

func (s *Service) preparar(ctx context.Context, in *Entrada, id uint64) error {
	if in.Rotina == nil && !in.Repete {
		in.Ate = ""
	}
	if in.Rotina != nil && *in.Rotina == "" && in.Ate > in.Data {
		in.SemHora = true // ocupa vários dias
	}
	if err := valida(in); err != nil {
		return err
	}
	if err := s.dentroDoPlano(ctx, in); err != nil {
		return err
	}
	return s.checar(ctx, *in, id)
}

func (s *Service) Excluir(ctx context.Context, id uint64) error {
	res, err := s.db.ExecContext(ctx, `DELETE FROM ag_compromissos WHERE id = ?`, id)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return httpx.NaoEncontrado("compromisso")
	}
	return nil
}

func (s *Service) Obter(ctx context.Context, id uint64) (*Compromisso, error) {
	var c Compromisso
	var dow int
	var rot, dias string
	err := s.db.QueryRowContext(ctx, `
		SELECT id, titulo, categoria, local, COALESCE(obs, ''), obrigatorio,
		       DATE_FORMAT(COALESCE(data, a_partir), '%Y-%m-%d'), COALESCE(dia_semana, 255), COALESCE(DATE_FORMAT(ate, '%Y-%m-%d'), ''),
		       inicio_min, duracao_min, COALESCE(repete, ''), COALESCE(dias_semana, ''), COALESCE(dia_mes, 0), COALESCE(vezes, 0),
		       COALESCE(plano_id, 0), sem_hora
		FROM ag_compromissos WHERE id = ?`, id).
		Scan(&c.ID, &c.Titulo, &c.Categoria, &c.Local, &c.Obs, &c.Obrigatorio, &c.Data, &dow, &c.Ate,
			&c.InicioMin, &c.DuracaoMin, &rot, &dias, &c.DiaMes, &c.Vezes, &c.PlanoID, &c.SemHora)
	if err == sql.ErrNoRows {
		return nil, httpx.NaoEncontrado("compromisso")
	}
	if err != nil {
		return nil, horarios.ErroBanco(err)
	}
	c.Dias = []string{}
	if dias != "" {
		c.Dias = strings.Split(dias, ",")
	}
	if dow != 255 {
		rot, c.Dias = "semana", []string{horarios.NomesDias[dow]}
	}
	c.Rotina, c.Repete = &rot, rot != ""
	return &c, nil
}

// O que vai para o banco, na ordem de colunasQuando.
const colunasQuando = `data = ?, a_partir = ?, ate = ?, dia_semana = ?, repete = ?, dias_semana = ?, dia_mes = ?, vezes = ?, plano_id = ?, sem_hora = ?`

func (in Entrada) valores() []any {
	nulo := func(tem bool, v any) any {
		if tem {
			return v
		}
		return nil
	}
	rot := *in.Rotina
	repete := rot != ""
	simples := in.semanaSimples()
	dow := 0
	if simples {
		t, _ := horarios.Parse(in.Data)
		dow = int(t.Weekday())
	}
	return []any{
		nulo(!repete, in.Data), nulo(repete, in.Data), nulo(in.Ate != "", in.Ate),
		nulo(simples, dow), nulo(repete && !simples, rot),
		nulo(rot == "semana" && !simples, strings.Join(in.Dias, ",")), nulo(rot == "mes", in.DiaMes),
		nulo(in.Vezes > 0, in.Vezes), nulo(in.PlanoID > 0, in.PlanoID), in.SemHora,
	}
}

func (s *Service) inserir(ctx context.Context, in Entrada) (uint64, error) {
	args := append([]any{in.Titulo, in.Categoria, in.Local, in.Obs, in.Obrigatorio, in.InicioMin, in.DuracaoMin}, in.valores()...)
	res, err := s.db.ExecContext(ctx, `
		INSERT INTO ag_compromissos SET titulo = ?, categoria = ?, local = ?, obs = NULLIF(?, ''), obrigatorio = ?,
		       inicio_min = ?, duracao_min = ?, `+colunasQuando, args...)
	if err != nil {
		return 0, horarios.ErroBanco(err)
	}
	id, err := res.LastInsertId()
	return uint64(id), err
}

func (s *Service) gravar(ctx context.Context, id uint64, in Entrada) error {
	args := append([]any{in.Titulo, in.Categoria, in.Local, in.Obs, in.Obrigatorio, in.InicioMin, in.DuracaoMin}, in.valores()...)
	_, err := s.db.ExecContext(ctx, `
		UPDATE ag_compromissos SET titulo = ?, categoria = ?, local = ?, obs = NULLIF(?, ''), obrigatorio = ?,
		       inicio_min = ?, duracao_min = ?, `+colunasQuando+` WHERE id = ?`, append(args, id)...)
	return err
}

// Marca um dia do compromisso como feito/pulado, ou desfaz.
func (s *Service) Marcar(ctx context.Context, id uint64, in MarcaEntrada) error {
	if _, ok := horarios.Parse(in.Data); !ok {
		return httpx.Invalido("data inválida (use AAAA-MM-DD)")
	}
	if in.Estado != "" && in.Estado != "feito" && in.Estado != "pulado" {
		return httpx.Invalido("estado deve ser feito, pulado ou vazio")
	}
	in.Nota = strings.TrimSpace(in.Nota)
	if in.Motivo != "" && (!Motivos[in.Motivo] || in.Estado != "pulado") {
		return httpx.Invalido("motivo inválido")
	}
	if len([]rune(in.Nota)) > 255 {
		return httpx.Invalido("a anotação vai até 255 letras")
	}
	l, err := horarios.Registros(ctx, s.db, `c.id = ?`, id)
	if err != nil {
		return err
	}
	if len(l) == 0 {
		return httpx.NaoEncontrado("compromisso")
	}
	if len(horarios.Expandir(l[0].Regra, in.Data, in.Data)) == 0 {
		return httpx.Invalido("este compromisso não acontece nesse dia")
	}
	if in.Estado == "" {
		_, err = s.db.ExecContext(ctx, `DELETE FROM ag_marcas WHERE compromisso_id = ? AND data = ?`, id, in.Data)
		return err
	}
	_, err = s.db.ExecContext(ctx, `
		INSERT INTO ag_marcas (compromisso_id, data, estado, motivo, nota) VALUES (?, ?, ?, NULLIF(?, ''), ?)
		ON DUPLICATE KEY UPDATE estado = VALUES(estado), motivo = VALUES(motivo), nota = VALUES(nota)`, id, in.Data, in.Estado, in.Motivo, in.Nota)
	return horarios.ErroBanco(err)
}
