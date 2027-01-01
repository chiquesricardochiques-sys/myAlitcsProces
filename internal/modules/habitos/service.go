package habitos

import (
	"context"
	"database/sql"
	"sort"
	"strings"
	"time"

	"gestor-api/internal/horarios"
	"gestor-api/internal/httpx"
)

type Service struct {
	db    *sql.DB
	agora func() time.Time
}

func NewService(db *sql.DB) *Service { return &Service{db: db, agora: horarios.Agora} }

func (s *Service) hoje() string { return horarios.Fmt(s.agora()) }

func erro(err error) error {
	if err != nil && strings.Contains(err.Error(), "Error 1146") && strings.Contains(err.Error(), "hb_") {
		return &httpx.Erro{Status: 503, Msg: "falta rodar o 3-habitos-e-meu-dia.sql no banco"}
	}
	return err
}

func faltaTabela(err error) bool {
	e, ok := err.(*httpx.Erro)
	return ok && e.Status == 503
}

// ---------- leitura ----------

// id 0 = todos.
func (s *Service) Listar(ctx context.Context, id uint64) ([]Habito, error) {
	out := []Habito{}
	err := s.ler(ctx, func(r *sql.Rows) error {
		var h Habito
		var dias string
		var hora sql.NullInt64
		if err := r.Scan(&h.ID, &h.Nome, &h.Objetivo, &h.Gatilho, &h.Acao, &h.Recompensa, &h.Ambiente, &h.Inicio, &h.PrazoDias, &h.FormadoEm, &dias, &hora, &h.CompromissoID); err != nil {
			return err
		}
		h.Dias, h.HoraMin, h.Historia = []string{}, inteiro(hora), map[string]string{}
		if dias != "" {
			h.Dias = strings.Split(dias, ",")
		}
		out = append(out, h)
		return nil
	}, `SELECT h.id, h.nome, h.objetivo, h.gatilho, h.acao, h.recompensa, h.ambiente, COALESCE(DATE_FORMAT(h.inicio, '%Y-%m-%d'), ''), h.prazo_dias,
		       COALESCE(DATE_FORMAT(h.formado_em, '%Y-%m-%d'), ''), COALESCE(h.dias_semana, ''), h.hora_min, COALESCE(c.id, 0)
		FROM hb_habitos h LEFT JOIN ag_compromissos c ON c.id = h.compromisso_id WHERE ? IN (0, h.id) ORDER BY h.id`, id)
	if err != nil || len(out) == 0 {
		return out, err
	}

	pos := map[uint64]int{}
	for i, h := range out {
		pos[h.ID] = i
	}
	err = s.ler(ctx, func(r *sql.Rows) error {
		var hid uint64
		var p, resp string
		if err := r.Scan(&hid, &p, &resp); err != nil {
			return err
		}
		if i, ok := pos[hid]; ok {
			out[i].Historia[p] = resp
		}
		return nil
	}, `SELECT habito_id, pergunta, resposta FROM hb_historia WHERE ? IN (0, habito_id)`, id)
	if err != nil && !faltaTabela(err) { // quem ainda não rodou o SQL de novo continua vendo os hábitos
		return nil, err
	}

	itens := map[uint64][2][]string{}
	err = s.ler(ctx, func(r *sql.Rows) error {
		var reg uint64
		var tipo, nome string
		if err := r.Scan(&reg, &tipo, &nome); err != nil {
			return err
		}
		x := itens[reg]
		if tipo == "sentimento" {
			x[0] = append(x[0], nome)
		} else {
			x[1] = append(x[1], nome)
		}
		itens[reg] = x
		return nil
	}, `SELECT i.registro_id, i.tipo, i.nome FROM hb_registro_itens i JOIN hb_registros r ON r.id = i.registro_id WHERE ? IN (0, r.habito_id) ORDER BY i.nome`, id)
	if err != nil {
		return nil, err
	}

	regs := map[uint64][]Registro{}
	tem := map[uint64]map[string]bool{}
	err = s.ler(ctx, func(r *sql.Rows) error {
		var hid uint64
		var x Registro
		var hora, min sql.NullInt64
		if err := r.Scan(&hid, &x.ID, &x.Data, &x.Aconteceu, &hora, &min, &x.Pensamento); err != nil {
			return err
		}
		x.HoraMin, x.Minutos = inteiro(hora), inteiro(min)
		x.Sentimentos, x.Contextos = lista(itens[x.ID][0]), lista(itens[x.ID][1])
		regs[hid] = append(regs[hid], x)
		if tem[hid] == nil {
			tem[hid] = map[string]bool{}
		}
		tem[hid][x.Data] = true
		return nil
	}, `SELECT habito_id, id, DATE_FORMAT(data, '%Y-%m-%d'), aconteceu, hora_min, minutos, pensamento FROM hb_registros WHERE ? IN (0, habito_id) ORDER BY data DESC, hora_min DESC, id DESC`, id)
	if err != nil {
		return nil, err
	}

	// A bolinha marcada na agenda vale, se não houver nada escrito aqui naquele dia.
	err = s.ler(ctx, func(r *sql.Rows) error {
		var hid uint64
		x := Registro{Sentimentos: []string{}, Contextos: []string{}}
		if err := r.Scan(&hid, &x.Data, &x.Aconteceu); err != nil {
			return err
		}
		if !tem[hid][x.Data] {
			regs[hid] = append(regs[hid], x)
		}
		return nil
	}, `SELECT h.id, DATE_FORMAT(m.data, '%Y-%m-%d'), `+daAgenda+` FROM hb_habitos h JOIN ag_marcas m ON m.compromisso_id = h.compromisso_id WHERE ? IN (0, h.id)`, id)
	if err != nil {
		return nil, err
	}

	for i := range out {
		l := regs[out[i].ID]
		if l == nil {
			l = []Registro{}
		}
		sort.SliceStable(l, func(a, b int) bool { return l[a].Data > l[b].Data })
		out[i].calcular(l, s.hoje())
	}
	return out, nil
}

// Na agenda, "feito" quer dizer que deu certo: no hábito de quebrar, é o dia em que não aconteceu.
const daAgenda = `(m.estado = 'feito') = (h.objetivo <> 'quebrar')`

func (s *Service) ler(ctx context.Context, f func(*sql.Rows) error, q string, args ...any) error {
	rows, err := s.db.QueryContext(ctx, q, args...)
	if err != nil {
		return erro(err)
	}
	defer rows.Close()
	for rows.Next() {
		if err := f(rows); err != nil {
			return err
		}
	}
	return rows.Err()
}

func (s *Service) obter(ctx context.Context, id uint64) (*Habito, error) {
	l, err := s.Listar(ctx, id)
	if err != nil {
		return nil, err
	}
	if len(l) == 0 {
		return nil, httpx.NaoEncontrado("hábito")
	}
	return &l[0], nil
}

func inteiro(n sql.NullInt64) *int {
	if !n.Valid {
		return nil
	}
	x := int(n.Int64)
	return &x
}

func lista(l []string) []string {
	if l == nil {
		return []string{}
	}
	return l
}

// ---------- o hábito ----------

func (in *Entrada) validar(hoje string) error {
	in.Nome = strings.TrimSpace(in.Nome)
	if in.Nome == "" || len([]rune(in.Nome)) > 140 {
		return httpx.Invalido("informe o nome do hábito (até 140 letras)")
	}
	for _, p := range []*string{&in.Gatilho, &in.Acao, &in.Recompensa, &in.Ambiente} {
		if *p = strings.TrimSpace(*p); len([]rune(*p)) > 200 {
			return httpx.Invalido("cada texto vai até 200 letras")
		}
	}
	if in.Objetivo != "entender" && in.Objetivo != "criar" && in.Objetivo != "quebrar" {
		return httpx.Invalido("o objetivo deve ser entender, criar ou quebrar")
	}
	if in.Inicio == "" && in.Objetivo != "entender" {
		in.Inicio = hoje
	}
	if _, ok := horarios.Parse(in.Inicio); !ok && in.Inicio != "" {
		return httpx.Invalido("data de início inválida (use AAAA-MM-DD)")
	}
	if in.PrazoDias == 0 {
		in.PrazoDias = 66
	}
	if in.PrazoDias < 7 || in.PrazoDias > 730 {
		return httpx.Invalido("o tempo previsto vai de 7 a 730 dias")
	}
	for _, d := range in.Dias {
		if !strings.Contains(" dom seg ter qua qui sex sab ", " "+d+" ") {
			return httpx.Invalido("dia da semana inválido")
		}
	}
	return horaValida(in.HoraMin)
}

func horaValida(h *int) error {
	if h != nil && (*h < 0 || *h >= 1440) {
		return httpx.Invalido("hora inválida")
	}
	return nil
}

const colunas = ` SET nome = ?, objetivo = ?, gatilho = ?, acao = ?, recompensa = ?, ambiente = ?, inicio = NULLIF(?, ''), prazo_dias = ?, dias_semana = NULLIF(?, ''), hora_min = ?`

func (in Entrada) valores() []any {
	return []any{in.Nome, in.Objetivo, in.Gatilho, in.Acao, in.Recompensa, in.Ambiente, in.Inicio, in.PrazoDias, strings.Join(in.Dias, ","), in.HoraMin}
}

func (s *Service) Criar(ctx context.Context, in Entrada) (uint64, error) {
	if err := in.validar(s.hoje()); err != nil {
		return 0, err
	}
	res, err := s.db.ExecContext(ctx, `INSERT INTO hb_habitos`+colunas, in.valores()...)
	if err != nil {
		return 0, erro(err)
	}
	id, err := res.LastInsertId()
	return uint64(id), err
}

func (s *Service) Atualizar(ctx context.Context, id uint64, in Entrada) error {
	h, err := s.obter(ctx, id)
	if err != nil {
		return err
	}
	if err := in.validar(s.hoje()); err != nil {
		return err
	}
	volta := ``
	if in.Objetivo != h.Objetivo {
		volta = `, formado_em = NULL` // mudou o que quer com ele: começa outra história
	}
	_, err = s.db.ExecContext(ctx, `UPDATE hb_habitos`+colunas+volta+` WHERE id = ?`, append(in.valores(), id)...)
	return err
}

// Leva os registros junto e, se estava na agenda, sai de lá também.
func (s *Service) Excluir(ctx context.Context, id uint64) error {
	h, err := s.obter(ctx, id)
	if err != nil {
		return err
	}
	return s.junto(ctx, func(tx *sql.Tx) error {
		if _, err := tx.ExecContext(ctx, `DELETE FROM hb_habitos WHERE id = ?`, id); err != nil {
			return err
		}
		_, err := tx.ExecContext(ctx, `DELETE FROM ag_compromissos WHERE id = ?`, h.CompromissoID)
		return err
	})
}

type HistoriaEntrada struct {
	Historia map[string]string `json:"historia"`
}

// Troca só as respostas que vieram; resposta vazia apaga.
func (s *Service) GravarHistoria(ctx context.Context, id uint64, in HistoriaEntrada) error {
	if _, err := s.obter(ctx, id); err != nil {
		return err
	}
	if len(in.Historia) > 20 {
		return httpx.Invalido("são no máximo 20 respostas")
	}
	for p, r := range in.Historia {
		r = strings.TrimSpace(r)
		if p == "" || len(p) > 30 || strings.Trim(p, "abcdefghijklmnopqrstuvwxyz_") != "" {
			return httpx.Invalido("pergunta inválida")
		}
		if len([]rune(r)) > 500 {
			return httpx.Invalido("cada resposta vai até 500 letras")
		}
		in.Historia[p] = r
	}
	return erro(s.junto(ctx, func(tx *sql.Tx) error {
		for p, r := range in.Historia {
			var err error
			if r == "" {
				_, err = tx.ExecContext(ctx, `DELETE FROM hb_historia WHERE habito_id = ? AND pergunta = ?`, id, p)
			} else {
				_, err = tx.ExecContext(ctx, `INSERT INTO hb_historia (habito_id, pergunta, resposta) VALUES (?, ?, ?) ON DUPLICATE KEY UPDATE resposta = VALUES(resposta)`, id, p, r)
			}
			if err != nil {
				return err
			}
		}
		return nil
	}))
}

type FormadoEntrada struct {
	Formado bool `json:"formado"`
}

func (s *Service) Formar(ctx context.Context, id uint64, in FormadoEntrada) error {
	h, err := s.obter(ctx, id)
	if err != nil {
		return err
	}
	if h.Fase == "entender" || h.Fase == "planejado" {
		return httpx.Invalido("esse hábito ainda não começou")
	}
	_, err = s.db.ExecContext(ctx, `UPDATE hb_habitos SET formado_em = IF(?, ?, NULL) WHERE id = ?`, in.Formado, s.hoje(), id)
	return err
}

type AgendaEntrada struct {
	CompromissoID uint64 `json:"compromisso_id"` // 0 = tira da agenda
}

// O compromisso é criado pela própria agenda, que confere os horários. Aqui só fica a ligação.
func (s *Service) LigarAgenda(ctx context.Context, id uint64, in AgendaEntrada) error {
	h, err := s.obter(ctx, id)
	if err != nil {
		return err
	}
	if in.CompromissoID == h.CompromissoID {
		return nil
	}
	if in.CompromissoID > 0 {
		var n int
		if err := s.db.QueryRowContext(ctx, `SELECT (SELECT COUNT(*) FROM ag_compromissos WHERE id = ?) - (SELECT COUNT(*) FROM hb_habitos WHERE compromisso_id = ?)`, in.CompromissoID, in.CompromissoID).Scan(&n); err != nil {
			return err
		}
		if n != 1 {
			return httpx.Invalido("esse compromisso não existe ou já é de outro hábito")
		}
	}
	return s.junto(ctx, func(tx *sql.Tx) error {
		if h.CompromissoID > 0 { // guarda o que só estava marcado na agenda antes de tirar de lá
			if _, err := tx.ExecContext(ctx, `
				INSERT INTO hb_registros (habito_id, data, aconteceu)
				SELECT h.id, m.data, `+daAgenda+` FROM hb_habitos h JOIN ag_marcas m ON m.compromisso_id = h.compromisso_id
				WHERE h.id = ? AND NOT EXISTS (SELECT 1 FROM hb_registros r WHERE r.habito_id = h.id AND r.data = m.data)`, id); err != nil {
				return err
			}
			if _, err := tx.ExecContext(ctx, `DELETE FROM ag_compromissos WHERE id = ?`, h.CompromissoID); err != nil {
				return err
			}
		}
		_, err := tx.ExecContext(ctx, `UPDATE hb_habitos SET compromisso_id = NULLIF(?, 0) WHERE id = ?`, in.CompromissoID, id)
		return err
	})
}

func (s *Service) junto(ctx context.Context, f func(*sql.Tx) error) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if err := f(tx); err != nil {
		return err
	}
	return tx.Commit()
}

// ---------- cada vez ----------

func limpar(l []string) ([]string, error) {
	vistos, out := map[string]bool{}, []string{}
	for _, x := range l {
		x = strings.Join(strings.Fields(x), " ")
		if len([]rune(x)) > 40 {
			return nil, httpx.Invalido("cada sentimento ou situação vai até 40 letras")
		}
		if k := strings.ToLower(x); x != "" && !vistos[k] {
			vistos[k] = true
			out = append(out, x)
		}
	}
	if len(out) > 20 {
		return nil, httpx.Invalido("são no máximo 20 por vez")
	}
	return out, nil
}

func (s *Service) Registrar(ctx context.Context, id uint64, in Registro) error {
	h, err := s.obter(ctx, id)
	if err != nil {
		return err
	}
	if _, ok := horarios.Parse(in.Data); !ok {
		return httpx.Invalido("data inválida (use AAAA-MM-DD)")
	}
	if in.Data > s.hoje() {
		return httpx.Invalido("esse dia ainda não chegou")
	}
	if err := horaValida(in.HoraMin); err != nil {
		return err
	}
	if in.Minutos != nil && (*in.Minutos < 1 || *in.Minutos > 1440) {
		return httpx.Invalido("o tempo vai de 1 minuto a 24 horas")
	}
	if in.Pensamento = strings.TrimSpace(in.Pensamento); len([]rune(in.Pensamento)) > 500 {
		return httpx.Invalido("o pensamento vai até 500 letras")
	}
	if in.Sentimentos, err = limpar(in.Sentimentos); err != nil {
		return err
	}
	if in.Contextos, err = limpar(in.Contextos); err != nil {
		return err
	}
	velha := ""
	if in.ID > 0 {
		for _, r := range h.Registros {
			if r.ID == in.ID {
				velha = r.Data
			}
		}
		if velha == "" {
			return httpx.NaoEncontrado("registro")
		}
	}
	return s.junto(ctx, func(tx *sql.Tx) error {
		const campos = ` SET habito_id = ?, data = ?, aconteceu = ?, hora_min = ?, minutos = ?, pensamento = ?`
		v := []any{id, in.Data, in.Aconteceu, in.HoraMin, in.Minutos, in.Pensamento}
		if in.ID == 0 {
			res, err := tx.ExecContext(ctx, `INSERT INTO hb_registros`+campos, v...)
			if err != nil {
				return err
			}
			n, err := res.LastInsertId()
			if err != nil {
				return err
			}
			in.ID = uint64(n)
		} else if _, err := tx.ExecContext(ctx, `UPDATE hb_registros`+campos+` WHERE id = ?`, append(v, in.ID)...); err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, `DELETE FROM hb_registro_itens WHERE registro_id = ?`, in.ID); err != nil {
			return err
		}
		for tipo, l := range map[string][]string{"sentimento": in.Sentimentos, "contexto": in.Contextos} {
			for _, n := range l {
				// IGNORE: para o banco, "Tedio" e "Tédio" são a mesma coisa
				if _, err := tx.ExecContext(ctx, `INSERT IGNORE INTO hb_registro_itens (registro_id, tipo, nome) VALUES (?, ?, ?)`, in.ID, tipo, n); err != nil {
					return err
				}
			}
		}
		if velha != "" && velha != in.Data {
			if err := avisarAgenda(ctx, tx, h, velha); err != nil {
				return err
			}
		}
		return avisarAgenda(ctx, tx, h, in.Data)
	})
}

func (s *Service) ApagarRegistro(ctx context.Context, reg uint64) error {
	var id uint64
	var data string
	err := s.db.QueryRowContext(ctx, `SELECT habito_id, DATE_FORMAT(data, '%Y-%m-%d') FROM hb_registros WHERE id = ?`, reg).Scan(&id, &data)
	if err == sql.ErrNoRows {
		return httpx.NaoEncontrado("registro")
	}
	if err != nil {
		return erro(err)
	}
	h, err := s.obter(ctx, id)
	if err != nil {
		return err
	}
	return s.junto(ctx, func(tx *sql.Tx) error {
		if _, err := tx.ExecContext(ctx, `DELETE FROM hb_registros WHERE id = ?`, reg); err != nil {
			return err
		}
		return avisarAgenda(ctx, tx, h, data)
	})
}

// Se o hábito está na agenda, a bolinha daquele dia fica igual ao que foi escrito aqui.
func avisarAgenda(ctx context.Context, tx *sql.Tx, h *Habito, data string) error {
	if h.CompromissoID == 0 || data < h.Inicio || !h.cai(data) {
		return nil
	}
	var n, sim int
	if err := tx.QueryRowContext(ctx, `SELECT COUNT(*), COALESCE(SUM(aconteceu), 0) FROM hb_registros WHERE habito_id = ? AND data = ?`, h.ID, data).Scan(&n, &sim); err != nil {
		return err
	}
	if n == 0 {
		_, err := tx.ExecContext(ctx, `DELETE FROM ag_marcas WHERE compromisso_id = ? AND data = ?`, h.CompromissoID, data)
		return err
	}
	estado := "pulado"
	if (sim > 0) == (h.Objetivo != "quebrar") {
		estado = "feito"
	}
	_, err := tx.ExecContext(ctx, `INSERT INTO ag_marcas (compromisso_id, data, estado) VALUES (?, ?, ?) ON DUPLICATE KEY UPDATE estado = VALUES(estado)`, h.CompromissoID, data, estado)
	return err
}
