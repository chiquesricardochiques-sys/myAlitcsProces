package painel

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
	"time"

	"gestor-api/internal/horarios"
)

type Service struct {
	db    *sql.DB
	agora func() time.Time
}

func NewService(db *sql.DB) *Service { return &Service{db: db, agora: time.Now} }

const limiteEsfriando = 5

type grupoReg struct {
	projeto  uint64
	nome     string
	kind     string
	n        int
	idadeMax int
	titulos  []string
}

// Painel junta as três fontes. Uma fonte que falha (ex.: tabela ainda não criada)
// não derruba a capa: ela entra em Falhas e as outras seguem.
func (s *Service) Painel(ctx context.Context) (*Painel, error) {
	hoje := s.agora().Format(layout)
	p := &Painel{Hoje: hoje, Indicadores: []Indicador{}, Falhas: []string{}}

	fontes := []struct {
		nome string
		fn   func(context.Context, string) ([]Indicador, error)
	}{
		{"projetos", s.projetos},
		{"agenda", s.agenda},
		{"estudo", s.estudo},
		{"competencias", s.competencias},
	}
	for _, f := range fontes {
		l, err := f.fn(ctx, hoje)
		if err != nil {
			p.Falhas = append(p.Falhas, f.nome)
			continue
		}
		p.Indicadores = append(p.Indicadores, l...)
	}

	Ordenar(p.Indicadores)
	nomes := map[string]string{"projetos": "Projetos", "agenda": "Agenda", "estudo": "Estudo", "competencias": "Competências"}
	ordemOrigens := []string{"projetos", "agenda", "estudo", "competencias"}
	por := map[string]*Origem{}
	for _, o := range ordemOrigens {
		por[o] = &Origem{Origem: o, Nome: nomes[o]}
	}
	for i := range p.Indicadores {
		ind := &p.Indicadores[i]
		ind.Camada = camadaDe(ind.Severidade)
		o := por[ind.Origem]
		o.N += ind.N
		switch ind.Severidade {
		case Critica:
			p.Semaforo.Critica++
			o.Critica++
		case Atencao:
			p.Semaforo.Atencao++
		default:
			p.Semaforo.Info++
		}
	}
	for _, o := range ordemOrigens {
		p.Origens = append(p.Origens, *por[o])
	}
	return p, nil
}

// ---------- projetos ----------

func (s *Service) projetos(ctx context.Context, hoje string) ([]Indicador, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT r.projeto_id, p.nome, r.titulo, r.status, t.status_padrao, JSON_LENGTH(t.status_lista),
		       COALESCE(DATE_FORMAT(r.data_ref, '%Y-%m-%d'), ''), DATE_FORMAT(r.atualizado_em, '%Y-%m-%d')
		FROM registros r
		JOIN projetos p      ON p.id = r.projeto_id AND p.status = 'ativo'
		JOIN plugin_tipos t  ON t.id = r.tipo_id AND t.privado = 0
		ORDER BY r.projeto_id, r.id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	grupos := map[string]*grupoReg{}
	var ordem []string
	for rows.Next() {
		var (
			pid                          uint64
			nome, titulo, status, padrao string
			qtd                          int
			dataRef, atualizado          string
		)
		if err := rows.Scan(&pid, &nome, &titulo, &status, &padrao, &qtd, &dataRef, &atualizado); err != nil {
			return nil, err
		}
		kind := ClassificarRegistro(status, padrao, qtd, dataRef, atualizado, hoje)
		if kind == "" {
			continue
		}
		chave := fmt.Sprintf("%d:%s", pid, kind)
		g := grupos[chave]
		if g == nil {
			g = &grupoReg{projeto: pid, nome: nome, kind: kind}
			grupos[chave] = g
			ordem = append(ordem, chave)
		}
		g.n++
		ref := atualizado
		if kind == KAtrasado || kind == KVencendo {
			ref = dataRef
		}
		if idade := diasEntre(ref, hoje); idade > g.idadeMax {
			g.idadeMax = idade
		}
		if len(g.titulos) < 3 {
			g.titulos = append(g.titulos, titulo)
		}
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	rotulo := map[string][2]string{
		KAtrasado:   {"atrasado", "atrasados"},
		KVencendo:   {"vencendo em até 7 dias", "vencendo em até 7 dias"},
		KAguardando: {"aguardando sua decisão", "aguardando sua decisão"},
		KParado:     {"parado há dias", "parados há dias"},
	}
	var out []Indicador
	for _, k := range ordem {
		g := grupos[k]
		r := rotulo[g.kind]
		out = append(out, Indicador{
			ID: "reg:" + k, Origem: "projetos", Tipo: g.kind,
			Severidade: SeveridadeRegistros(g.kind, g.idadeMax),
			Titulo:     plural(g.n, r[0], r[1]), Texto: strings.Join(g.titulos, " · "),
			N: g.n, Projeto: g.nome, Rota: Rota{Tela: "Projeto", ProjetoID: g.projeto},
		})
	}

	// Projeto sem movimento: ninguém mexeu há DiasProjeto dias.
	pr, err := s.db.QueryContext(ctx, `
		SELECT p.id, p.nome,
		       DATE_FORMAT(GREATEST(p.atualizado_em, COALESCE(MAX(r.atualizado_em), p.atualizado_em)), '%Y-%m-%d')
		FROM projetos p LEFT JOIN registros r ON r.projeto_id = p.id
		WHERE p.status = 'ativo' GROUP BY p.id, p.nome, p.atualizado_em`)
	if err != nil {
		return out, nil
	}
	defer pr.Close()
	for pr.Next() {
		var id uint64
		var nome, ult string
		if pr.Scan(&id, &nome, &ult) != nil {
			continue
		}
		if d := diasEntre(ult, hoje); d >= DiasProjeto {
			out = append(out, Indicador{
				ID: fmt.Sprintf("proj:%d:parado", id), Origem: "projetos", Tipo: "projeto_parado",
				Severidade: Info, Titulo: fmt.Sprintf("sem movimento há %d dias", d), Texto: "Abra e decida: seguir, pausar ou arquivar.",
				N: 1, Projeto: nome, Rota: Rota{Tela: "Projeto", ProjetoID: id},
			})
		}
	}
	return out, nil
}

// ---------- estudo ----------

func (s *Service) estudo(ctx context.Context, hoje string) ([]Indicador, error) {
	var out []Indicador

	rows, err := s.db.QueryContext(ctx, `
		SELECT e.tema_id, t.nome, e.tipo, DATEDIFF(e.data, ?)
		FROM ap_encontros e JOIN ap_temas t ON t.id = e.tema_id
		WHERE e.feito_em IS NULL AND e.data <= DATE_ADD(?, INTERVAL 2 DAY)
		ORDER BY e.data`, hoje, hoje)
	if err != nil {
		return nil, err
	}
	nomeTipo := map[string]string{"e": "Estreia", "r": "Reencontro", "c": "Conquista"}
	for rows.Next() {
		var id uint64
		var nome, tipo string
		var dias int
		if err := rows.Scan(&id, &nome, &tipo, &dias); err != nil {
			rows.Close()
			return nil, err
		}
		sev, ok := SeveridadeEncontro(dias)
		if !ok {
			continue
		}
		quando := "hoje"
		switch {
		case dias < 0:
			quando = fmt.Sprintf("atrasado %d dia(s)", -dias)
		case dias > 0:
			quando = fmt.Sprintf("em %d dia(s)", dias)
		}
		out = append(out, Indicador{
			ID: fmt.Sprintf("enc:%d:%s", id, tipo), Origem: "estudo", Tipo: "encontro", Severidade: sev,
			Titulo: nomeTipo[tipo] + " " + quando, Texto: nome, N: 1,
			Rota: Rota{Tela: "Tema", TemaID: id, Encontro: tipo},
		})
	}
	rows.Close()

	// Temas em andamento: último estudo e minutos da semana (segunda a hoje).
	tr, err := s.db.QueryContext(ctx, `
		SELECT t.id, t.nome, t.horas_semana,
		       COALESCE(DATE_FORMAT(MAX(s.data), '%Y-%m-%d'), DATE_FORMAT(est.feito_em, '%Y-%m-%d')),
		       COALESCE(SUM(CASE WHEN s.data >= DATE_SUB(?, INTERVAL WEEKDAY(?) DAY) THEN s.minutos ELSE 0 END), 0)
		FROM ap_temas t
		JOIN ap_encontros est ON est.tema_id = t.id AND est.tipo = 'e' AND est.feito_em IS NOT NULL
		JOIN ap_encontros con ON con.tema_id = t.id AND con.tipo = 'c' AND con.feito_em IS NULL
		LEFT JOIN ap_sessoes s ON s.tema_id = t.id
		GROUP BY t.id, t.nome, t.horas_semana, est.feito_em`, hoje, hoje)
	if err != nil {
		return out, nil
	}
	defer tr.Close()
	abaixo, esperadoTotal := 0, 0
	var nomesAbaixo []string
	for tr.Next() {
		var id uint64
		var nome string
		var horas float64
		var ultimo sql.NullString
		var feito int
		if tr.Scan(&id, &nome, &horas, &ultimo, &feito) != nil {
			continue
		}
		if d, ok := Esfriando(ultimo.String, true, 0, hoje, limiteEsfriando); ok {
			sev := Info
			if d >= 10 {
				sev = Atencao
			}
			out = append(out, Indicador{
				ID: fmt.Sprintf("tema:%d:esfriando", id), Origem: "estudo", Tipo: "tema_esfriando", Severidade: sev,
				Titulo: fmt.Sprintf("sem estudar há %d dias", d), Texto: nome, N: 1,
				Rota: Rota{Tela: "Tema", TemaID: id},
			})
		}
		if esp, atras := MetaSemana(int(horas*60), feito, hoje); atras {
			abaixo++
			esperadoTotal += esp - feito
			nomesAbaixo = append(nomesAbaixo, nome)
		}
	}
	if abaixo > 0 {
		out = append(out, Indicador{
			ID: "estudo:meta_semana", Origem: "estudo", Tipo: "meta_semana", Severidade: Atencao,
			Titulo: plural(abaixo, "tema abaixo da meta da semana", "temas abaixo da meta da semana"),
			Texto:  fmt.Sprintf("Faltam ~%d min para estar em dia · %s", esperadoTotal, strings.Join(nomesAbaixo, ", ")),
			N:      abaixo, Rota: Rota{Tela: "Aprender"},
		})
	}
	return out, nil
}

// ---------- competências ----------

func (s *Service) competencias(ctx context.Context, hoje string) ([]Indicador, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT c.id, c.nome, c.revisao_dias,
		       (SELECT DATE_FORMAT(MAX(a.data), '%Y-%m-%d') FROM cp_avaliacoes a WHERE a.competencia_id = c.id)
		FROM cp_competencias c ORDER BY c.ordem, c.id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var semNota, vencidas, breves []string
	maxAtraso := 0
	for rows.Next() {
		var id uint64
		var nome string
		var rev int
		var ult sql.NullString
		if rows.Scan(&id, &nome, &rev, &ult) != nil {
			continue
		}
		if !ult.Valid {
			semNota = append(semNota, nome)
			continue
		}
		prox := somaDias(ult.String, rev)
		switch d := diasEntre(hoje, prox); {
		case d < 0:
			vencidas = append(vencidas, nome)
			if -d > maxAtraso {
				maxAtraso = -d
			}
		case d <= 14:
			breves = append(breves, nome)
		}
	}
	resumo := func(l []string) string {
		if len(l) > 3 {
			return strings.Join(l[:3], " · ") + fmt.Sprintf(" · +%d", len(l)-3)
		}
		return strings.Join(l, " · ")
	}
	rota := Rota{Tela: "Competencias", Aba: "revisar"}
	var out []Indicador
	if len(vencidas) > 0 {
		sev := Atencao
		if maxAtraso >= 30 {
			sev = Critica
		}
		out = append(out, Indicador{ID: "comp:vencidas", Origem: "competencias", Tipo: "revisao_vencida", Severidade: sev,
			Titulo: plural(len(vencidas), "revisão vencida", "revisões vencidas"), Texto: resumo(vencidas), N: len(vencidas), Rota: rota})
	}
	if len(breves) > 0 {
		out = append(out, Indicador{ID: "comp:breves", Origem: "competencias", Tipo: "revisao_breve", Severidade: Info,
			Titulo: plural(len(breves), "revisão nas próximas 2 semanas", "revisões nas próximas 2 semanas"), Texto: resumo(breves), N: len(breves), Rota: rota})
	}
	if len(semNota) > 0 {
		out = append(out, Indicador{ID: "comp:sem_nota", Origem: "competencias", Tipo: "sem_nota", Severidade: Info,
			Titulo: plural(len(semNota), "competência sem nota", "competências sem nota"), Texto: resumo(semNota), N: len(semNota), Rota: rota})
	}
	return out, nil
}

// ---------- agenda ----------

func (s *Service) agenda(ctx context.Context, hoje string) ([]Indicador, error) {
	itens, err := horarios.Carregar(ctx, s.db, hoje, somaDias(hoje, 6))
	if err != nil {
		return nil, err
	}
	horarios.MarcarConflitos(itens)
	horarios.Ordenar(itens)

	agora := s.agora()
	min := agora.Hour()*60 + agora.Minute()
	amanha := somaDias(hoje, 1)

	var hojeTodos, obrigHoje, obrigAmanha []horarios.Item
	choques := 0
	for _, it := range itens {
		if it.Conflito {
			choques++
		}
		if it.Estado != "" {
			continue
		}
		if it.Data == hoje && it.Origem == horarios.OrigemAgenda {
			hojeTodos = append(hojeTodos, it)
			if it.Obrigatorio && (it.InicioMin < 0 || it.InicioMin+it.DuracaoMin > min) {
				obrigHoje = append(obrigHoje, it)
			}
		}
		if it.Data == amanha && it.Origem == horarios.OrigemAgenda && it.Obrigatorio {
			obrigAmanha = append(obrigAmanha, it)
		}
	}
	lista := func(l []horarios.Item) string {
		var p []string
		for i, it := range l {
			if i == 3 {
				p = append(p, fmt.Sprintf("+%d", len(l)-3))
				break
			}
			if it.InicioMin < 0 {
				p = append(p, it.Titulo) // só tem o dia, como a conta fixa
				continue
			}
			p = append(p, horarios.Hora(it.InicioMin)+" "+it.Titulo)
		}
		return strings.Join(p, " · ")
	}
	rota := Rota{Tela: "Agenda"}
	var out []Indicador
	if len(obrigHoje) > 0 {
		out = append(out, Indicador{ID: "ag:obrig_hoje", Origem: "agenda", Tipo: "obrigatorio_hoje", Severidade: Atencao,
			Titulo: plural(len(obrigHoje), "compromisso que não pode faltar hoje", "compromissos que não podem faltar hoje"),
			Texto:  lista(obrigHoje), N: len(obrigHoje), Rota: rota})
	}
	if len(hojeTodos) > len(obrigHoje) {
		out = append(out, Indicador{ID: "ag:hoje", Origem: "agenda", Tipo: "hoje", Severidade: Info,
			Titulo: plural(len(hojeTodos), "compromisso hoje", "compromissos hoje"), Texto: lista(hojeTodos), N: len(hojeTodos), Rota: rota})
	}
	if len(obrigAmanha) > 0 {
		out = append(out, Indicador{ID: "ag:obrig_amanha", Origem: "agenda", Tipo: "obrigatorio_amanha", Severidade: Info,
			Titulo: plural(len(obrigAmanha), "compromisso que não pode faltar amanhã", "compromissos que não podem faltar amanhã"),
			Texto:  lista(obrigAmanha), N: len(obrigAmanha), Rota: rota})
	}
	if choques > 0 {
		out = append(out, Indicador{ID: "ag:choques", Origem: "agenda", Tipo: "choque", Severidade: Atencao,
			Titulo: plural(choques, "horário em choque nos próximos 7 dias", "horários em choque nos próximos 7 dias"),
			Texto:  "Dois compromissos no mesmo horário. Abra a agenda para resolver.", N: choques, Rota: rota})
	}
	return out, nil
}
