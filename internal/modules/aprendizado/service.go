package aprendizado

import (
	"context"
	"strings"
	"time"

	"gestor-api/internal/horarios"
	"gestor-api/internal/httpx"
)

type Service struct {
	repo *Repository
	// relógio injetável (testes)
	agora func() time.Time
}

func NewService(repo *Repository) *Service {
	return &Service{repo: repo, agora: time.Now}
}

func (s *Service) hoje() string { return fmtData(s.agora()) }

var perguntasValidas = map[string]bool{"mist": true, "grand": true, "goal": true, "why": true, "quem": true, "conq": true}

// -------------------------------------------------
// Montagem: temas + estrutura + encontros + minutos
// -------------------------------------------------

type montado struct {
	row     temaRow
	blocos  []Bloco
	resumo  TemaResumo
	encontr []Encontro
}

func (s *Service) montar(ctx context.Context, temas []temaRow) ([]*montado, error) {
	ids := make([]uint64, len(temas))
	for i, t := range temas {
		ids[i] = t.ID
	}
	hoje := s.hoje()
	semana := semanaDe(hoje)

	est, err := s.repo.Estrutura(ctx, ids)
	if err != nil {
		return nil, err
	}
	enc, err := s.repo.Encontros(ctx, ids)
	if err != nil {
		return nil, err
	}
	notas, err := s.repo.Notas(ctx, ids)
	if err != nil {
		return nil, err
	}
	mins, err := s.repo.MinutosPorTema(ctx, semana)
	if err != nil {
		return nil, err
	}

	lista := make([]*montado, 0, len(temas))
	for _, t := range temas {
		m := &montado{row: t, blocos: []Bloco{}}
		for _, bp := range est.Blocos[t.ID] {
			b := *bp
			zerarSemana(&b, semana)
			if b.Repete != "" && len(b.Topicos) > 0 {
				v := vezDoBloco(b.Topicos, b.rodUltimo, b.rodSemana, semana)
				b.VezID = &v
			}
			m.blocos = append(m.blocos, b)
		}
		codificar(m.blocos, t.Numeracao)
		total, feitos := 0, 0
		for bi := range m.blocos {
			for ti := range m.blocos[bi].Topicos {
				x := &m.blocos[bi].Topicos[ti]
				x.Fracao = fracao(*x)
			}
		}
		for _, x := range caminho(m.blocos) {
			total++
			if x.Concluido {
				feitos++
			}
		}

		m.encontr = enc[t.ID]
		if m.encontr == nil {
			m.encontr = []Encontro{}
		}
		prox := proximoEncontro(m.encontr, hoje)

		r := TemaResumo{
			ID: t.ID, Nome: t.Nome, Objetivo: t.Objetivo, Cor: t.Cor,
			PaiID: t.PaiID, ProjetoID: t.ProjetoID, ProjetoNome: t.ProjetoNome,
			Progresso: progresso(m.blocos), TopicosTotal: total, TopicosFeitos: feitos,
			Proximo: proximo(m.blocos), Encontro: prox, MinutosSemana: mins[t.ID],
		}
		for _, e := range m.encontr {
			if e.Tipo == "e" && e.FeitoEm != nil {
				r.EstreiaFeita = true
			}
		}
		if ns := notas[t.ID]; len(ns) > 0 {
			v := ns[len(ns)-1].Nota
			r.UltimaNota = &v
		}
		m.resumo = r
		lista = append(lista, m)
	}
	return lista, nil
}

// -------------------------------------------------
// Resumo (dashboard)
// -------------------------------------------------

func (s *Service) Resumo(ctx context.Context) (*Resumo, error) {
	temas, err := s.repo.Temas(ctx, 0)
	if err != nil {
		return nil, err
	}
	ms, err := s.montar(ctx, temas)
	if err != nil {
		return nil, err
	}

	hoje := s.hoje()
	semana := semanaDe(hoje)
	res := &Resumo{Hoje: hoje, Temas: []TemaResumo{}, AgendaHoje: []Horario{}, Encontros: []Encontro{}, Dias: []DiaEstudo{}}

	nomes := map[uint64]string{}
	for _, m := range ms {
		res.Temas = append(res.Temas, m.resumo)
		nomes[m.row.ID] = m.row.Nome
		if m.resumo.Progresso < 100 || m.resumo.TopicosTotal == 0 {
			res.TemasAtivos++
		}
		if e := m.resumo.Encontro; e != nil && e.Dias <= 0 {
			// guarda o nome do tema no campo Nome ("Reencontro · Programação")
			ec := *e
			ec.TemaID = m.row.ID
			ec.Nome = e.Nome + " · " + m.row.Nome
			res.Encontros = append(res.Encontros, ec)
		}
	}

	agenda, err := s.horarios(ctx, 0, hoje, hoje)
	if err != nil {
		return nil, err
	}
	for _, d := range agenda {
		for _, h := range d.Horarios {
			res.AgendaHoje = append(res.AgendaHoje, h)
		}
	}

	desde := somaDias(hoje, -13)
	dias, err := s.repo.MinutosPorDia(ctx, desde)
	if err != nil {
		return nil, err
	}
	porDia := map[string]diaMin{}
	for _, d := range dias {
		porDia[d.Data] = d
	}
	comEstudo := map[string]bool{}
	for i := 13; i >= 0; i-- {
		d := somaDias(hoje, -i)
		x := porDia[d]
		res.Dias = append(res.Dias, DiaEstudo{Data: d, Minutos: x.Minutos})
		if x.Minutos > 0 {
			comEstudo[d] = true
		}
		if d >= semana {
			res.MinutosSemana += x.Minutos
			res.SessoesSemana += x.Sessoes
		}
	}
	// a sequência pode passar de 14 dias: busca um pouco mais
	longos, err := s.repo.MinutosPorDia(ctx, somaDias(hoje, -120))
	if err != nil {
		return nil, err
	}
	todos := map[string]bool{}
	for _, d := range longos {
		if d.Minutos > 0 {
			todos[d.Data] = true
		}
	}
	for k := range comEstudo {
		todos[k] = true
	}
	res.Sequencia = sequencia(todos, hoje)
	return res, nil
}

// -------------------------------------------------
// Temas
// -------------------------------------------------

func (s *Service) Temas(ctx context.Context, projetoID uint64) ([]TemaResumo, error) {
	temas, err := s.repo.Temas(ctx, projetoID)
	if err != nil {
		return nil, err
	}
	ms, err := s.montar(ctx, temas)
	if err != nil {
		return nil, err
	}
	out := make([]TemaResumo, 0, len(ms))
	for _, m := range ms {
		out = append(out, m.resumo)
	}
	return out, nil
}

func (s *Service) Tema(ctx context.Context, id uint64) (*TemaCompleto, error) {
	t, err := s.repo.Tema(ctx, id)
	if err != nil {
		return nil, err
	}
	if t == nil {
		return nil, httpx.NaoEncontrado("tema")
	}
	ms, err := s.montar(ctx, []temaRow{*t})
	if err != nil {
		return nil, err
	}
	m := ms[0]

	perg, err := s.repo.Perguntas(ctx, id)
	if err != nil {
		return nil, err
	}
	notas, err := s.repo.Notas(ctx, []uint64{id})
	if err != nil {
		return nil, err
	}
	diario, err := s.repo.Diario(ctx, id)
	if err != nil {
		return nil, err
	}
	sess, err := s.repo.Sessoes(ctx, id)
	if err != nil {
		return nil, err
	}
	hoje := s.hoje()
	grade, err := s.horarios(ctx, id, hoje, somaDias(hoje, 13))
	if err != nil {
		return nil, err
	}

	tc := &TemaCompleto{
		TemaResumo:  m.resumo,
		Motivo:      t.Motivo,
		HorasSemana: t.HorasSemana,
		DiasSemana:  t.DiasSemana,
		Numeracao:   t.Numeracao,
		Perguntas:   perg,
		Blocos:      m.blocos,
		Encontros:   m.encontr,
		Notas:       notas[id],
		Diario:      diario,
		Sessoes:     sess,
		Grade:       []Horario{},
	}
	if tc.Notas == nil {
		tc.Notas = []Nota{}
	}
	// tempo de cada sessão = horas por semana / dias por semana
	if t.DiasSemana > 0 {
		tc.MinSessao = int(t.HorasSemana * 60 / float64(t.DiasSemana))
	}
	for _, d := range grade {
		tc.Grade = append(tc.Grade, d.Horarios...)
	}
	return tc, nil
}

func (s *Service) CriarTema(ctx context.Context, in CriarTemaInput) (*TemaCompleto, error) {
	nome := strings.TrimSpace(in.Nome)
	if nome == "" {
		return nil, httpx.Invalido("dê um nome ao tema")
	}
	if in.ProjetoID != nil && *in.ProjetoID > 0 {
		ok, err := s.repo.ProjetoExiste(ctx, *in.ProjetoID)
		if err != nil {
			return nil, err
		}
		if !ok {
			return nil, httpx.Invalido("projeto não existe")
		}
	}
	if in.PaiID != nil && *in.PaiID > 0 {
		ok, err := s.repo.TemaExiste(ctx, *in.PaiID)
		if err != nil {
			return nil, err
		}
		if !ok {
			return nil, httpx.Invalido("tema de origem não existe")
		}
	}
	horas, dias := 4.0, 4
	if in.HorasSemana != nil {
		horas = *in.HorasSemana
	}
	if in.DiasSemana != nil {
		dias = *in.DiasSemana
	}
	if horas <= 0 || horas > 80 {
		return nil, httpx.Invalido("horas por semana deve ficar entre 0,5 e 80")
	}
	if dias < 1 || dias > 7 {
		return nil, httpx.Invalido("dias por semana deve ficar entre 1 e 7")
	}
	num := in.Numeracao
	if num != "1" {
		num = "A"
	}
	estreia := s.hoje()
	if in.EstreiaEm != "" {
		if _, ok := parseData(in.EstreiaEm); !ok {
			return nil, httpx.Invalido("data da estreia inválida (use AAAA-MM-DD)")
		}
		estreia = in.EstreiaEm
	}

	existentes, err := s.repo.Temas(ctx, 0)
	if err != nil {
		return nil, err
	}

	tx, err := s.repo.DB.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	id, err := s.repo.InserirTema(ctx, tx, temaRow{
		Nome: nome, Objetivo: strings.TrimSpace(in.Objetivo), Motivo: strings.TrimSpace(in.Motivo),
		HorasSemana: horas, DiasSemana: dias, Numeracao: num, Cor: len(existentes) % 8,
		PaiID: in.PaiID, ProjetoID: in.ProjetoID,
	})
	if err != nil {
		return nil, err
	}
	// estreia hoje, reencontro em 10 dias, conquista em 20
	for tipo, soma := range map[string]int{"e": 0, "r": 10, "c": 20} {
		if err := s.repo.InserirEncontro(ctx, tx, id, tipo, somaDias(estreia, soma)); err != nil {
			return nil, err
		}
	}
	if in.Objetivo != "" {
		if _, err := tx.ExecContext(ctx, `INSERT INTO ap_perguntas (tema_id, chave, resposta) VALUES (?, 'goal', ?)`, id, strings.TrimSpace(in.Objetivo)); err != nil {
			return nil, err
		}
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return s.Tema(ctx, id)
}

func (s *Service) AtualizarTema(ctx context.Context, id uint64, in AtualizarTemaInput) (*TemaCompleto, error) {
	t, err := s.repo.Tema(ctx, id)
	if err != nil {
		return nil, err
	}
	if t == nil {
		return nil, httpx.NaoEncontrado("tema")
	}
	if in.Nome != nil {
		n := strings.TrimSpace(*in.Nome)
		if n == "" {
			return nil, httpx.Invalido("o nome não pode ficar vazio")
		}
		t.Nome = n
	}
	if in.Objetivo != nil {
		t.Objetivo = strings.TrimSpace(*in.Objetivo)
	}
	if in.Motivo != nil {
		t.Motivo = strings.TrimSpace(*in.Motivo)
	}
	if in.HorasSemana != nil {
		if *in.HorasSemana <= 0 || *in.HorasSemana > 80 {
			return nil, httpx.Invalido("horas por semana deve ficar entre 0,5 e 80")
		}
		t.HorasSemana = *in.HorasSemana
	}
	if in.DiasSemana != nil {
		if *in.DiasSemana < 1 || *in.DiasSemana > 7 {
			return nil, httpx.Invalido("dias por semana deve ficar entre 1 e 7")
		}
		t.DiasSemana = *in.DiasSemana
	}
	if in.Numeracao != nil {
		if *in.Numeracao == "1" {
			t.Numeracao = "1"
		} else {
			t.Numeracao = "A"
		}
	}
	if in.Cor != nil {
		if *in.Cor < 0 || *in.Cor > 7 {
			return nil, httpx.Invalido("cor deve ficar entre 0 e 7")
		}
		t.Cor = *in.Cor
	}
	if in.ProjetoID != nil {
		if *in.ProjetoID == 0 {
			t.ProjetoID = nil
		} else {
			ok, err := s.repo.ProjetoExiste(ctx, *in.ProjetoID)
			if err != nil {
				return nil, err
			}
			if !ok {
				return nil, httpx.Invalido("projeto não existe")
			}
			t.ProjetoID = in.ProjetoID
		}
	}
	if in.PaiID != nil {
		if *in.PaiID == 0 {
			t.PaiID = nil
		} else {
			if *in.PaiID == id {
				return nil, httpx.Invalido("um tema não pode vir dele mesmo")
			}
			ok, err := s.repo.TemaExiste(ctx, *in.PaiID)
			if err != nil {
				return nil, err
			}
			if !ok {
				return nil, httpx.Invalido("tema de origem não existe")
			}
			t.PaiID = in.PaiID
		}
	}
	if err := s.repo.AtualizarTema(ctx, *t); err != nil {
		return nil, err
	}
	return s.Tema(ctx, id)
}

func (s *Service) ExcluirTema(ctx context.Context, id uint64) error {
	ok, err := s.repo.ExcluirTema(ctx, id)
	if err != nil {
		return err
	}
	if !ok {
		return httpx.NaoEncontrado("tema")
	}
	return nil
}

func (s *Service) SalvarPerguntas(ctx context.Context, id uint64, in map[string]string) (*TemaCompleto, error) {
	ok, err := s.repo.TemaExiste(ctx, id)
	if err != nil {
		return nil, err
	}
	if !ok {
		return nil, httpx.NaoEncontrado("tema")
	}
	for k := range in {
		if !perguntasValidas[k] {
			return nil, httpx.Invalido("pergunta desconhecida: " + k)
		}
	}
	for k, v := range in {
		if err := s.repo.SalvarPergunta(ctx, id, k, strings.TrimSpace(v)); err != nil {
			return nil, err
		}
	}
	return s.Tema(ctx, id)
}

// -------------------------------------------------
// Caminho: blocos, tópicos, itens
// -------------------------------------------------

func validaRepete(r string) (string, error) {
	switch r {
	case "", "semana":
		return r, nil
	}
	return "", httpx.Invalido("repete deve ser vazio ou \"semana\"")
}

func (s *Service) CriarBloco(ctx context.Context, temaID uint64, in CriarBlocoInput) (*TemaCompleto, error) {
	ok, err := s.repo.TemaExiste(ctx, temaID)
	if err != nil {
		return nil, err
	}
	if !ok {
		return nil, httpx.NaoEncontrado("tema")
	}
	nome := strings.TrimSpace(in.Nome)
	if nome == "" {
		return nil, httpx.Invalido("dê um nome ao bloco")
	}
	rep, err := validaRepete(in.Repete)
	if err != nil {
		return nil, err
	}
	ordem, err := s.repo.ProximaOrdemBloco(ctx, temaID)
	if err != nil {
		return nil, err
	}
	tx, err := s.repo.DB.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	bid, err := s.repo.InserirBloco(ctx, tx, temaID, nome, rep, ordem)
	if err != nil {
		return nil, err
	}
	o := 0
	for _, n := range in.Topicos {
		n = strings.TrimSpace(n)
		if n == "" {
			continue
		}
		if _, err := s.repo.InserirTopico(ctx, tx, temaID, bid, n, "", 50, 40, o); err != nil {
			return nil, err
		}
		o++
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return s.Tema(ctx, temaID)
}

func (s *Service) AtualizarBloco(ctx context.Context, id uint64, in AtualizarBlocoInput) (*TemaCompleto, error) {
	temaID, repete, ok, err := s.repo.BlocoDoTema(ctx, id)
	if err != nil {
		return nil, err
	}
	if !ok {
		return nil, httpx.NaoEncontrado("bloco")
	}
	var nome string
	if err := s.repo.DB.QueryRowContext(ctx, `SELECT nome FROM ap_blocos WHERE id = ?`, id).Scan(&nome); err != nil {
		return nil, err
	}
	if in.Nome != nil {
		n := strings.TrimSpace(*in.Nome)
		if n == "" {
			return nil, httpx.Invalido("o nome não pode ficar vazio")
		}
		nome = n
	}
	if in.Repete != nil {
		r, err := validaRepete(*in.Repete)
		if err != nil {
			return nil, err
		}
		repete = r
	}
	if err := s.repo.AtualizarBloco(ctx, id, nome, repete); err != nil {
		return nil, err
	}
	return s.Tema(ctx, temaID)
}

func (s *Service) ExcluirBloco(ctx context.Context, id uint64) (*TemaCompleto, error) {
	temaID, _, ok, err := s.repo.BlocoDoTema(ctx, id)
	if err != nil {
		return nil, err
	}
	if !ok {
		return nil, httpx.NaoEncontrado("bloco")
	}
	if _, err := s.repo.ExcluirBloco(ctx, id); err != nil {
		return nil, err
	}
	return s.Tema(ctx, temaID)
}

func validaPeso(p int, campo string) error {
	if p < 0 || p > 100 {
		return httpx.Invalido(campo + " deve ficar entre 0 e 100")
	}
	return nil
}

func (s *Service) CriarTopico(ctx context.Context, blocoID uint64, in CriarTopicoInput) (*TemaCompleto, error) {
	temaID, _, ok, err := s.repo.BlocoDoTema(ctx, blocoID)
	if err != nil {
		return nil, err
	}
	if !ok {
		return nil, httpx.NaoEncontrado("bloco")
	}
	nome := strings.TrimSpace(in.Nome)
	if nome == "" {
		return nil, httpx.Invalido("dê um nome ao tópico")
	}
	peso, div := 50, 40
	if in.Peso != nil {
		peso = *in.Peso
	}
	if in.Divisao != nil {
		div = *in.Divisao
	}
	if err := validaPeso(peso, "peso"); err != nil {
		return nil, err
	}
	if err := validaPeso(div, "divisão"); err != nil {
		return nil, err
	}
	ordem, err := s.repo.ProximaOrdemTopico(ctx, blocoID)
	if err != nil {
		return nil, err
	}
	if _, err := s.repo.InserirTopico(ctx, s.repo.DB, temaID, blocoID, nome, strings.TrimSpace(in.Motivo), peso, div, ordem); err != nil {
		return nil, err
	}
	return s.Tema(ctx, temaID)
}

func (s *Service) AtualizarTopico(ctx context.Context, id uint64, in AtualizarTopicoInput) (*TemaCompleto, error) {
	t, err := s.repo.Topico(ctx, id)
	if err != nil {
		return nil, err
	}
	if t == nil {
		return nil, httpx.NaoEncontrado("tópico")
	}
	semana := semanaDe(s.hoje())
	if in.Nome != nil {
		n := strings.TrimSpace(*in.Nome)
		if n == "" {
			return nil, httpx.Invalido("o nome não pode ficar vazio")
		}
		t.Nome = n
	}
	if in.Motivo != nil {
		t.Motivo = strings.TrimSpace(*in.Motivo)
	}
	if in.Peso != nil {
		if err := validaPeso(*in.Peso, "peso"); err != nil {
			return nil, err
		}
		t.Peso = *in.Peso
	}
	if in.Divisao != nil {
		if err := validaPeso(*in.Divisao, "divisão"); err != nil {
			return nil, err
		}
		t.Divisao = *in.Divisao
	}
	if in.Pulado != nil {
		t.Pulado = *in.Pulado
	}
	if in.DependeID != nil {
		if *in.DependeID == 0 {
			t.DependeID = 0
		} else {
			if *in.DependeID == id {
				return nil, httpx.Invalido("um tópico não pode depender dele mesmo")
			}
			d, err := s.repo.Topico(ctx, *in.DependeID)
			if err != nil {
				return nil, err
			}
			if d == nil || d.TemaID != t.TemaID {
				return nil, httpx.Invalido("dependência precisa ser de outro tópico do mesmo tema")
			}
			t.DependeID = *in.DependeID
		}
	}
	if in.BlocoID != nil && *in.BlocoID != t.BlocoID {
		tid, _, ok, err := s.repo.BlocoDoTema(ctx, *in.BlocoID)
		if err != nil {
			return nil, err
		}
		if !ok || tid != t.TemaID {
			return nil, httpx.Invalido("bloco precisa ser do mesmo tema")
		}
		t.BlocoID = *in.BlocoID
	}
	_, repete, _, err := s.repo.BlocoDoTema(ctx, t.BlocoID)
	if err != nil {
		return nil, err
	}
	if in.Concluido != nil {
		// bloco semanal: começa a semana limpa antes de marcar
		if repete != "" && t.ItemSemana != semana {
			if err := s.repo.ReiniciarItens(ctx, t.ID, semana); err != nil {
				return nil, err
			}
			t.ItemSemana = semana
		}
		t.Concluido = *in.Concluido
		if repete != "" && t.Concluido {
			if err := s.repo.MarcarVez(ctx, t.BlocoID, t.ID, semana); err != nil {
				return nil, err
			}
		}
	}
	if err := s.repo.AtualizarTopico(ctx, *t); err != nil {
		return nil, err
	}
	return s.Tema(ctx, t.TemaID)
}

func (s *Service) ExcluirTopico(ctx context.Context, id uint64) (*TemaCompleto, error) {
	t, err := s.repo.Topico(ctx, id)
	if err != nil {
		return nil, err
	}
	if t == nil {
		return nil, httpx.NaoEncontrado("tópico")
	}
	if _, err := s.repo.ExcluirTopico(ctx, id); err != nil {
		return nil, err
	}
	return s.Tema(ctx, t.TemaID)
}

func (s *Service) CriarItem(ctx context.Context, topicoID uint64, in CriarItemInput) (*TemaCompleto, error) {
	t, err := s.repo.Topico(ctx, topicoID)
	if err != nil {
		return nil, err
	}
	if t == nil {
		return nil, httpx.NaoEncontrado("tópico")
	}
	txt := strings.TrimSpace(in.Texto)
	if txt == "" {
		return nil, httpx.Invalido("escreva o item")
	}
	if _, err := s.repo.InserirItem(ctx, topicoID, txt); err != nil {
		return nil, err
	}
	return s.Tema(ctx, t.TemaID)
}

func (s *Service) AtualizarItem(ctx context.Context, id uint64, in AtualizarItemInput) (*TemaCompleto, error) {
	topID, texto, ok, found, err := s.repo.Item(ctx, id)
	if err != nil {
		return nil, err
	}
	if !found {
		return nil, httpx.NaoEncontrado("item")
	}
	t, err := s.repo.Topico(ctx, topID)
	if err != nil {
		return nil, err
	}
	if t == nil {
		return nil, httpx.NaoEncontrado("tópico")
	}
	if in.Texto != nil {
		n := strings.TrimSpace(*in.Texto)
		if n == "" {
			return nil, httpx.Invalido("o item não pode ficar vazio")
		}
		texto = n
	}
	if in.Ok != nil {
		_, repete, _, err := s.repo.BlocoDoTema(ctx, t.BlocoID)
		if err != nil {
			return nil, err
		}
		if repete != "" {
			semana := semanaDe(s.hoje())
			if t.ItemSemana != semana {
				if err := s.repo.ReiniciarItens(ctx, topID, semana); err != nil {
					return nil, err
				}
				ok = false
			}
			if *in.Ok {
				if err := s.repo.MarcarVez(ctx, t.BlocoID, topID, semana); err != nil {
					return nil, err
				}
			}
		}
		ok = *in.Ok
	}
	if err := s.repo.AtualizarItem(ctx, id, texto, ok); err != nil {
		return nil, err
	}
	return s.Tema(ctx, t.TemaID)
}

func (s *Service) ExcluirItem(ctx context.Context, id uint64) (*TemaCompleto, error) {
	topID, _, _, found, err := s.repo.Item(ctx, id)
	if err != nil {
		return nil, err
	}
	if !found {
		return nil, httpx.NaoEncontrado("item")
	}
	t, err := s.repo.Topico(ctx, topID)
	if err != nil {
		return nil, err
	}
	if _, err := s.repo.ExcluirItem(ctx, id); err != nil {
		return nil, err
	}
	return s.Tema(ctx, t.TemaID)
}

// -------------------------------------------------
// Encontros
// -------------------------------------------------

func tipoEncontro(t string) error {
	if t != "e" && t != "r" && t != "c" {
		return httpx.Invalido("tipo de encontro deve ser e, r ou c")
	}
	return nil
}

func (s *Service) Remarcar(ctx context.Context, temaID uint64, tipo string, in RemarcarInput) (*TemaCompleto, error) {
	if err := tipoEncontro(tipo); err != nil {
		return nil, err
	}
	if _, ok := parseData(in.Data); !ok {
		return nil, httpx.Invalido("data inválida (use AAAA-MM-DD)")
	}
	ok, err := s.repo.RemarcarEncontro(ctx, temaID, tipo, in.Data)
	if err != nil {
		return nil, err
	}
	if !ok {
		// MySQL com clientFoundRows devolve 1 mesmo sem mudança; 0 = não existe
		return nil, httpx.NaoEncontrado("encontro")
	}
	return s.Tema(ctx, temaID)
}

func (s *Service) ConcluirEncontro(ctx context.Context, temaID uint64, tipo string, in ConcluirEncontroInput) (*TemaCompleto, error) {
	if err := tipoEncontro(tipo); err != nil {
		return nil, err
	}
	for _, n := range []*int{in.Nota, in.Sintonia} {
		if n != nil && (*n < 0 || *n > 10) {
			return nil, httpx.Invalido("a nota vai de 0 a 10")
		}
	}
	ok, err := s.repo.TemaExiste(ctx, temaID)
	if err != nil {
		return nil, err
	}
	if !ok {
		return nil, httpx.NaoEncontrado("tema")
	}
	hoje := s.hoje()
	feito, err := s.repo.ConcluirEncontro(ctx, temaID, tipo, hoje)
	if err != nil {
		return nil, err
	}
	if !feito {
		return nil, httpx.Conflito("este encontro já foi feito (ou não existe)")
	}
	if in.Sintonia != nil {
		if err := s.repo.InserirNota(ctx, temaID, "i", *in.Sintonia, hoje); err != nil {
			return nil, err
		}
	}
	if in.Nota != nil {
		if err := s.repo.InserirNota(ctx, temaID, tipo, *in.Nota, hoje); err != nil {
			return nil, err
		}
	}
	for _, r := range in.Respostas {
		txt := strings.TrimSpace(r.Texto)
		if txt == "" {
			continue
		}
		if err := s.repo.InserirDiario(ctx, temaID, tipo, strings.TrimSpace(r.Pergunta), txt, hoje); err != nil {
			return nil, err
		}
	}
	return s.Tema(ctx, temaID)
}

// -------------------------------------------------
// Sessões de estudo
// -------------------------------------------------

func (s *Service) RegistrarSessao(ctx context.Context, temaID uint64, in SessaoInput) (*TemaCompleto, error) {
	ok, err := s.repo.TemaExiste(ctx, temaID)
	if err != nil {
		return nil, err
	}
	if !ok {
		return nil, httpx.NaoEncontrado("tema")
	}
	if in.Minutos < 1 || in.Minutos > 600 {
		return nil, httpx.Invalido("minutos deve ficar entre 1 e 600")
	}
	if in.TopicoID != nil && *in.TopicoID > 0 {
		t, err := s.repo.Topico(ctx, *in.TopicoID)
		if err != nil {
			return nil, err
		}
		if t == nil || t.TemaID != temaID {
			return nil, httpx.Invalido("tópico não é deste tema")
		}
	}
	hoje := s.hoje()
	if _, err := s.repo.InserirSessao(ctx, temaID, in.TopicoID, in.Minutos, hoje); err != nil {
		return nil, err
	}
	if txt := strings.TrimSpace(in.Anotacao); txt != "" {
		if err := s.repo.InserirDiario(ctx, temaID, "s", "Ao fechar o estudo", txt, hoje); err != nil {
			return nil, err
		}
	}
	return s.Tema(ctx, temaID)
}

// -------------------------------------------------
// Grade
// -------------------------------------------------

func (s *Service) horarios(ctx context.Context, temaID uint64, de, ate string) ([]Dia, error) {
	rows, err := s.repo.Grade(ctx, temaID)
	if err != nil {
		return nil, err
	}
	mk, err := s.repo.Marcas(ctx, de, ate)
	if err != nil {
		return nil, err
	}
	porDia := map[string][]Horario{}
	for _, g := range rows {
		for _, d := range ocorrencias(g, de, ate) {
			if mk[uitoa(g.ID)+"|"+d+"|pulado"] {
				continue
			}
			porDia[d] = append(porDia[d], Horario{
				ID: g.ID, TemaID: g.TemaID, TemaNome: g.TemaNome, Cor: g.Cor,
				TopicoID: g.TopicoID, TopicoNome: g.TopicoNome, Data: d,
				InicioMin: g.InicioMin, DuracaoMin: g.DuracaoMin,
				Repete: g.Data == "", Feito: mk[uitoa(g.ID)+"|"+d+"|feito"],
			})
		}
	}
	out := []Dia{}
	d, ok := parseData(de)
	fim, ok2 := parseData(ate)
	if !ok || !ok2 {
		return out, nil
	}
	for !d.After(fim) {
		k := fmtData(d)
		hs := porDia[k]
		if hs == nil {
			hs = []Horario{}
		}
		// ordena por início
		for i := 1; i < len(hs); i++ {
			for j := i; j > 0 && hs[j].InicioMin < hs[j-1].InicioMin; j-- {
				hs[j], hs[j-1] = hs[j-1], hs[j]
			}
		}
		out = append(out, Dia{Data: k, Horarios: hs})
		d = d.AddDate(0, 0, 1)
	}
	return out, nil
}

func (s *Service) Grade(ctx context.Context, de, ate string, temaID uint64) ([]Dia, error) {
	if de == "" {
		de = s.hoje()
	}
	if ate == "" {
		ate = somaDias(de, 6)
	}
	if _, ok := parseData(de); !ok {
		return nil, httpx.Invalido("data inicial inválida")
	}
	if _, ok := parseData(ate); !ok {
		return nil, httpx.Invalido("data final inválida")
	}
	if diasEntre(de, ate) < 0 || diasEntre(de, ate) > 62 {
		return nil, httpx.Invalido("o período deve ter de 1 a 63 dias")
	}
	return s.horarios(ctx, temaID, de, ate)
}

func (s *Service) validaHorario(ctx context.Context, in HorarioInput) (gradeRow, error) {
	var g gradeRow
	ok, err := s.repo.TemaExiste(ctx, in.TemaID)
	if err != nil {
		return g, err
	}
	if !ok {
		return g, httpx.Invalido("tema não existe")
	}
	if in.TopicoID != nil && *in.TopicoID > 0 {
		t, err := s.repo.Topico(ctx, *in.TopicoID)
		if err != nil {
			return g, err
		}
		if t == nil || t.TemaID != in.TemaID {
			return g, httpx.Invalido("tópico não é deste tema")
		}
	}
	if _, ok := parseData(in.Data); !ok {
		return g, httpx.Invalido("data inválida (use AAAA-MM-DD)")
	}
	if in.InicioMin < 0 || in.InicioMin >= 24*60 {
		return g, httpx.Invalido("início fora do dia")
	}
	if in.DuracaoMin < 5 || in.DuracaoMin > 600 || in.InicioMin+in.DuracaoMin > 24*60 {
		return g, httpx.Invalido("duração deve ter de 5 a 600 minutos e terminar no mesmo dia")
	}
	g = gradeRow{TemaID: in.TemaID, TopicoID: in.TopicoID, InicioMin: in.InicioMin, DuracaoMin: in.DuracaoMin}
	if in.Repete {
		g.DiaSemana = diaSemana(in.Data)
		g.APartir = in.Data
	} else {
		g.Data = in.Data
	}
	return g, nil
}

// Confere com a agenda (e com os outros horários de estudo). A pessoa pode
// seguir mesmo assim mandando forcar=true. Sem as tabelas da agenda, não bloqueia.
func (s *Service) conferirChoque(ctx context.Context, in HorarioInput, ignorarID uint64) error {
	if in.Forcar {
		return nil
	}
	l, err := horarios.Buscar(ctx, s.repo.DB, horarios.Candidato{
		Data: in.Data, Repete: in.Repete, InicioMin: in.InicioMin, DuracaoMin: in.DuracaoMin,
		IgnorarOrigem: horarios.OrigemEstudo, IgnorarID: ignorarID,
	})
	if err != nil || len(l) == 0 {
		return nil
	}
	return horarios.ErroConflito(l)
}

func (s *Service) CriarHorario(ctx context.Context, in HorarioInput) (uint64, error) {
	g, err := s.validaHorario(ctx, in)
	if err != nil {
		return 0, err
	}
	if err := s.conferirChoque(ctx, in, 0); err != nil {
		return 0, err
	}
	return s.repo.InserirGrade(ctx, g)
}

func (s *Service) AtualizarHorario(ctx context.Context, id uint64, in HorarioInput) error {
	atual, err := s.repo.GradeUm(ctx, id)
	if err != nil {
		return err
	}
	if atual == nil {
		return httpx.NaoEncontrado("horário")
	}
	g, err := s.validaHorario(ctx, in)
	if err != nil {
		return err
	}
	if err := s.conferirChoque(ctx, in, id); err != nil {
		return err
	}
	g.ID = id
	return s.repo.AtualizarGrade(ctx, g)
}

func (s *Service) ExcluirHorario(ctx context.Context, id uint64) error {
	ok, err := s.repo.ExcluirGrade(ctx, id)
	if err != nil {
		return err
	}
	if !ok {
		return httpx.NaoEncontrado("horário")
	}
	return nil
}

// Marca um dia de um horário como feito ou pulado (ou desfaz).
func (s *Service) Marcar(ctx context.Context, id uint64, in MarcaInput) error {
	if in.Tipo != "feito" && in.Tipo != "pulado" {
		return httpx.Invalido("tipo deve ser feito ou pulado")
	}
	if _, ok := parseData(in.Data); !ok {
		return httpx.Invalido("data inválida (use AAAA-MM-DD)")
	}
	g, err := s.repo.GradeUm(ctx, id)
	if err != nil {
		return err
	}
	if g == nil {
		return httpx.NaoEncontrado("horário")
	}
	if len(ocorrencias(*g, in.Data, in.Data)) == 0 {
		return httpx.Invalido("este horário não acontece nesse dia")
	}
	return s.repo.Marcar(ctx, id, in.Data, in.Tipo, in.Ativo)
}
