package meudia

import (
	"context"
	"database/sql"
	"strings"

	"gestor-api/internal/horarios"
	"gestor-api/internal/httpx"
	"gestor-api/internal/modules/habitos"
)

type Dia struct {
	Data      string   `json:"data"`
	Espera    string   `json:"espera"`
	Saiu      string   `json:"saiu"` // mal | medio | bem | vazio
	Diferente string   `json:"diferente"`
	Paradas   []Parada `json:"paradas"` // na ordem da hora
}

type Ligacao struct {
	ID     uint64 `json:"id"`   // a vez do gatilho, ou o registro do hábito
	De     uint64 `json:"de"`   // o gatilho, ou o hábito
	Nome   string `json:"nome"` // dele
	criado bool
}

type Parada struct {
	ID           uint64            `json:"id"`
	Parte        string            `json:"parte"` // inicio | durante | fim
	HoraMin      *int              `json:"hora_min"`
	Energia      int               `json:"energia"` // 1 a 5; 0 = não disse
	Nota         string            `json:"nota"`
	MomentoID    uint64            `json:"momento_id"`
	FrequenciaID uint64            `json:"frequencia_id"`
	Efeito       string            `json:"efeito"` // bom | ruim | vazio: como foi o gatilho
	Gatilhos     []Ligacao         `json:"gatilhos"`
	Habitos      []Ligacao         `json:"habitos"`
	Momentos     []uint64          `json:"momentos"`    // os registros das frequências
	Efeitos      map[uint64]string `json:"efeitos"`     // gatilho: bom | ruim | vazio
	Frequencias  []uint64          `json:"frequencias"` // todas, a principal primeiro
	Medidas      map[string]int    `json:"medidas"`     // motivacao, confianca, ritmo, competitividade: 1 a 5
	Sentimentos  []string          `json:"sentimentos"`
	data         string
	extras       []Ligacao // as frequências além da principal
}

type ParadaEntrada struct {
	ID           uint64   `json:"id"`
	Data         string   `json:"data"`
	Parte        string   `json:"parte"`
	HoraMin      *int     `json:"hora_min"`
	Energia      int      `json:"energia"`
	Nota         string   `json:"nota"`
	FrequenciaID uint64   `json:"frequencia_id"`
	Efeito       string   `json:"efeito"`
	Gatilhos     []uint64 `json:"gatilhos"`
	Habitos      []uint64 `json:"habitos"`
	// Só o aplicativo novo manda estes. Sem o campo, fica como está.
	Efeitos     map[uint64]string `json:"efeitos"`
	Frequencias []uint64          `json:"frequencias"` // todas, a principal primeiro
	Medidas     map[string]int    `json:"medidas"`     // motivacao, confianca, ritmo, competitividade: 1 a 5
	Sentimentos []string          `json:"sentimentos"`
	// Do cabeçalho. Sem o campo, fica como está.
	Espera    *string `json:"espera"`
	Saiu      *string `json:"saiu"`
	Diferente *string `json:"diferente"`
}

type Modelo struct {
	ID           uint64         `json:"id"`
	Nome         string         `json:"nome"`
	Parte        string         `json:"parte"`
	Energia      int            `json:"energia"`
	FrequenciaID uint64         `json:"frequencia_id"`
	Efeito       string         `json:"efeito"`
	Saiu         string         `json:"saiu"`
	Gatilhos     []uint64       `json:"gatilhos"`
	Habitos      []uint64       `json:"habitos"`
	Frequencias  []uint64       `json:"frequencias"` // todas, a principal primeiro
	Medidas      map[string]int `json:"medidas"`     // motivacao, confianca, ritmo, competitividade: 1 a 5
	Sentimentos  []string       `json:"sentimentos"`
}

type Tudo struct {
	Dias     []Dia    `json:"dias"` // do mais novo para o mais velho
	Modelos  []Modelo `json:"modelos"`
	Completo bool     `json:"completo"` // esta API já tem medidas, sentimentos e várias frequências
}

type Service struct {
	db  *sql.DB
	hab *habitos.Service
}

func NewService(db *sql.DB) *Service { return &Service{db: db, hab: habitos.NewService(db)} }

func erro(err error) error {
	if err != nil && strings.Contains(err.Error(), "Error 1146") {
		return &httpx.Erro{Status: 503, Msg: "falta rodar o 7-dia-completo.sql no banco (depois do 3-habitos-e-meu-dia.sql)"}
	}
	return err
}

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

// paradas lê as que passam no filtro, na ordem do dia, com tudo o que está ligado a elas.
func (s *Service) paradas(ctx context.Context, filtro string, arg any) ([]Parada, error) {
	out, pos := []Parada{}, map[uint64]int{}
	err := s.ler(ctx, func(r *sql.Rows) error {
		p := Parada{Gatilhos: []Ligacao{}, Habitos: []Ligacao{}, Momentos: []uint64{}, Efeitos: map[uint64]string{}, Frequencias: []uint64{}, Medidas: map[string]int{}, Sentimentos: []string{}}
		var hora sql.NullInt64
		if err := r.Scan(&p.ID, &p.data, &p.Parte, &hora, &p.Energia, &p.Nota, &p.MomentoID, &p.FrequenciaID); err != nil {
			return err
		}
		if hora.Valid {
			n := int(hora.Int64)
			p.HoraMin = &n
		}
		if p.FrequenciaID > 0 {
			p.Frequencias, p.Momentos = append(p.Frequencias, p.FrequenciaID), append(p.Momentos, p.MomentoID)
		}
		pos[p.ID] = len(out)
		out = append(out, p)
		return nil
	}, `SELECT p.id, DATE_FORMAT(p.data, '%Y-%m-%d'), p.parte, p.hora_min, COALESCE(p.energia, 0), p.nota, COALESCE(p.momento_id, 0), COALESCE(m.frequencia_id, 0)
		FROM md_paradas p LEFT JOIN fr_momentos m ON m.id = p.momento_id WHERE `+filtro+`
		ORDER BY p.data, (p.parte = 'inicio') DESC, (p.parte = 'fim'), p.hora_min, p.id`, arg)
	if err != nil {
		return nil, err
	}
	misto := map[uint64]bool{}
	err = s.ler(ctx, func(r *sql.Rows) error {
		var id uint64
		var l Ligacao
		var efeito string
		if err := r.Scan(&id, &l.ID, &l.De, &l.Nome, &efeito); err != nil {
			return err
		}
		p := &out[pos[id]]
		if len(p.Gatilhos) == 0 {
			p.Efeito = efeito
		} else if p.Efeito != efeito || misto[id] {
			p.Efeito, misto[id] = "", true
		}
		p.Gatilhos = append(p.Gatilhos, l)
		p.Efeitos[l.De] = efeito
		return nil
	}, `SELECT p.id, v.id, g.id, g.nome, COALESCE(v.efeito, '') FROM md_paradas p JOIN md_parada_gatilhos x ON x.parada_id = p.id
		JOIN gt_vezes v ON v.id = x.vez_id JOIN gt_gatilhos g ON g.id = v.gatilho_id WHERE `+filtro+` ORDER BY g.id, v.id`, arg)
	if err != nil {
		return nil, err
	}
	err = s.ler(ctx, func(r *sql.Rows) error {
		var id uint64
		var l Ligacao
		if err := r.Scan(&id, &l.ID, &l.De, &l.Nome, &l.criado); err != nil {
			return err
		}
		out[pos[id]].Habitos = append(out[pos[id]].Habitos, l)
		return nil
	}, `SELECT p.id, v.id, h.id, h.nome, x.criado FROM md_paradas p JOIN md_parada_habitos x ON x.parada_id = p.id
		JOIN hb_registros v ON v.id = x.registro_id JOIN hb_habitos h ON h.id = v.habito_id WHERE `+filtro+` ORDER BY h.id, v.id`, arg)
	if err != nil {
		return nil, err
	}
	err = s.ler(ctx, func(r *sql.Rows) error {
		var id uint64
		var l Ligacao
		if err := r.Scan(&id, &l.ID, &l.De); err != nil {
			return err
		}
		p := &out[pos[id]]
		p.extras = append(p.extras, l)
		p.Frequencias, p.Momentos = append(p.Frequencias, l.De), append(p.Momentos, l.ID)
		return nil
	}, `SELECT p.id, m.id, m.frequencia_id FROM md_paradas p JOIN md_parada_momentos x ON x.parada_id = p.id
		JOIN fr_momentos m ON m.id = x.momento_id WHERE `+filtro+` ORDER BY m.id`, arg)
	if err != nil {
		return nil, err
	}
	err = s.ler(ctx, func(r *sql.Rows) error {
		var id uint64
		var k string
		var v int
		if err := r.Scan(&id, &k, &v); err != nil {
			return err
		}
		if v > 0 {
			out[pos[id]].Medidas[k] = v
		} else {
			out[pos[id]].Sentimentos = append(out[pos[id]].Sentimentos, k)
		}
		return nil
	}, `SELECT x.parada_id, x.medida, x.valor FROM md_medidas x JOIN md_paradas p ON p.id = x.parada_id WHERE `+filtro+`
		UNION ALL SELECT x.parada_id, x.nome, 0 FROM md_sentimentos x JOIN md_paradas p ON p.id = x.parada_id WHERE `+filtro, arg, arg)
	return out, err
}

func (s *Service) Listar(ctx context.Context, de string) (*Tudo, error) {
	if de == "" {
		de = horarios.Fmt(horarios.Agora().AddDate(0, 0, -89))
	} else if _, ok := horarios.Parse(de); !ok {
		return nil, httpx.Invalido("data inválida (use AAAA-MM-DD)")
	}
	t := &Tudo{Dias: []Dia{}, Modelos: []Modelo{}, Completo: true}
	pos := map[string]int{}
	err := s.ler(ctx, func(r *sql.Rows) error {
		d := Dia{Paradas: []Parada{}}
		err := r.Scan(&d.Data, &d.Espera, &d.Saiu, &d.Diferente)
		pos[d.Data] = len(t.Dias)
		t.Dias = append(t.Dias, d)
		return err
	}, `SELECT DATE_FORMAT(data, '%Y-%m-%d'), espera, COALESCE(saiu, ''), diferente FROM md_dias WHERE data >= ? ORDER BY data DESC`, de)
	if err != nil {
		return nil, err
	}
	ps, err := s.paradas(ctx, "p.data >= ?", de)
	if err != nil {
		return nil, err
	}
	for _, p := range ps {
		if i, ok := pos[p.data]; ok {
			t.Dias[i].Paradas = append(t.Dias[i].Paradas, p)
		}
	}
	mp := map[uint64]int{}
	err = s.ler(ctx, func(r *sql.Rows) error {
		m := Modelo{Gatilhos: []uint64{}, Habitos: []uint64{}, Frequencias: []uint64{}, Medidas: map[string]int{}, Sentimentos: []string{}}
		err := r.Scan(&m.ID, &m.Nome, &m.Parte, &m.Energia, &m.FrequenciaID, &m.Efeito, &m.Saiu)
		if m.FrequenciaID > 0 {
			m.Frequencias = append(m.Frequencias, m.FrequenciaID)
		}
		mp[m.ID] = len(t.Modelos)
		t.Modelos = append(t.Modelos, m)
		return err
	}, `SELECT id, nome, parte, COALESCE(energia, 0), COALESCE(frequencia_id, 0), COALESCE(efeito, ''), COALESCE(saiu, '') FROM md_modelos ORDER BY id`)
	if err != nil {
		return nil, err
	}
	err = s.ler(ctx, func(r *sql.Rows) error {
		var gat bool
		var id, de uint64
		if err := r.Scan(&gat, &id, &de); err != nil {
			return err
		}
		if i, ok := mp[id]; ok && gat {
			t.Modelos[i].Gatilhos = append(t.Modelos[i].Gatilhos, de)
		} else if ok {
			t.Modelos[i].Habitos = append(t.Modelos[i].Habitos, de)
		}
		return nil
	}, `SELECT 1, modelo_id, gatilho_id FROM md_modelo_gatilhos UNION ALL SELECT 0, modelo_id, habito_id FROM md_modelo_habitos`)
	if err != nil {
		return nil, err
	}
	err = s.ler(ctx, func(r *sql.Rows) error {
		var id, freq uint64
		if err := r.Scan(&id, &freq); err != nil {
			return err
		}
		if i, ok := mp[id]; ok && !contem(t.Modelos[i].Frequencias, freq) {
			t.Modelos[i].Frequencias = append(t.Modelos[i].Frequencias, freq)
		}
		return nil
	}, `SELECT modelo_id, frequencia_id FROM md_modelo_frequencias ORDER BY frequencia_id`)
	if err != nil {
		return nil, err
	}
	for i := range t.Modelos { // quem só conhece uma frequência recebe a primeira
		if m := &t.Modelos[i]; m.FrequenciaID == 0 && len(m.Frequencias) > 0 {
			m.FrequenciaID = m.Frequencias[0]
		}
	}
	err = s.ler(ctx, func(r *sql.Rows) error {
		var id uint64
		var k string
		var v int
		if err := r.Scan(&id, &k, &v); err != nil {
			return err
		}
		if i, ok := mp[id]; ok && v > 0 {
			t.Modelos[i].Medidas[k] = v
		} else if ok {
			t.Modelos[i].Sentimentos = append(t.Modelos[i].Sentimentos, k)
		}
		return nil
	}, `SELECT modelo_id, medida, valor FROM md_modelo_medidas UNION ALL SELECT modelo_id, nome, 0 FROM md_modelo_sentimentos`)
	return t, err
}

// conferirMais limpa e confere o que a análise completa tem a mais.
func conferirMais(medidas map[string]int, sentimentos []string, frequencias []uint64) error {
	for k, v := range medidas {
		if !umDe(k, "motivacao", "confianca", "ritmo", "competitividade") {
			return httpx.Invalido("medida inválida")
		}
		if v < 0 || v > 5 {
			return httpx.Invalido("cada medida vai de 1 a 5, ou 0 para deixar em branco")
		}
	}
	if len(sentimentos) > 20 || len(frequencias) > 20 {
		return httpx.Invalido("são no máximo 20 sentimentos e 20 frequências por vez")
	}
	for i, x := range sentimentos {
		sentimentos[i] = strings.Join(strings.Fields(x), " ")
		if n := len([]rune(sentimentos[i])); n == 0 || n > 40 {
			return httpx.Invalido("cada sentimento vai até 40 letras")
		}
	}
	return nil
}

// gravarMais troca as medidas e os sentimentos de uma parada ou de um modelo. nil = fica como está.
func gravarMais(ctx context.Context, tx *sql.Tx, tMedidas, tSentimentos, coluna string, id uint64, medidas map[string]int, sentimentos []string) error {
	if medidas != nil {
		if _, err := tx.ExecContext(ctx, `DELETE FROM `+tMedidas+` WHERE `+coluna+` = ?`, id); err != nil {
			return err
		}
		for k, v := range medidas {
			if v == 0 {
				continue
			}
			if _, err := tx.ExecContext(ctx, `INSERT INTO `+tMedidas+` (`+coluna+`, medida, valor) VALUES (?, ?, ?)`, id, k, v); err != nil {
				return err
			}
		}
	}
	if sentimentos != nil {
		if _, err := tx.ExecContext(ctx, `DELETE FROM `+tSentimentos+` WHERE `+coluna+` = ?`, id); err != nil {
			return err
		}
		for _, x := range sentimentos { // IGNORE: para o banco, "Tedio" e "Tédio" são a mesma coisa
			if _, err := tx.ExecContext(ctx, `INSERT IGNORE INTO `+tSentimentos+` (`+coluna+`, nome) VALUES (?, ?)`, id, x); err != nil {
				return err
			}
		}
	}
	return nil
}

// outrasFrequencias acerta as que vão além da principal. nil = ficam as que já estavam.
func outrasFrequencias(ctx context.Context, tx *sql.Tx, velha *Parada, in ParadaEntrada) error {
	quer := in.Frequencias
	if quer == nil {
		for _, l := range velha.extras {
			quer = append(quer, l.De)
		}
	}
	tem := map[uint64]bool{in.FrequenciaID: true}
	for _, l := range velha.extras {
		if tem[l.De] || !contem(quer, l.De) {
			if _, err := tx.ExecContext(ctx, `DELETE FROM fr_momentos WHERE id = ?`, l.ID); err != nil {
				return err
			}
			continue
		}
		tem[l.De] = true
		if _, err := tx.ExecContext(ctx, `UPDATE fr_momentos SET data = ?, hora_min = ? WHERE id = ?`, in.Data, in.HoraMin, l.ID); err != nil {
			return err
		}
	}
	for _, f := range quer {
		if tem[f] {
			continue
		}
		tem[f] = true
		m, err := inserir(ctx, tx, `INSERT INTO fr_momentos SET frequencia_id = ?, data = ?, hora_min = ?`, f, in.Data, in.HoraMin)
		if err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, `INSERT INTO md_parada_momentos (parada_id, momento_id) VALUES (?, ?)`, in.ID, m); err != nil {
			return err
		}
	}
	return nil
}

func umDe(x string, l ...string) bool {
	for _, y := range l {
		if x == y {
			return true
		}
	}
	return false
}

func semRepetir(l []uint64) []uint64 {
	visto, out := map[uint64]bool{}, []uint64{}
	for _, x := range l {
		if !visto[x] {
			visto[x] = true
			out = append(out, x)
		}
	}
	return out
}

func conferir(parte string, energia int, efeito, saiu string) error {
	if !umDe(parte, "inicio", "durante", "fim") {
		return httpx.Invalido("a parte do dia é inicio, durante ou fim")
	}
	if energia < 0 || energia > 5 {
		return httpx.Invalido("a energia vai de 1 a 5")
	}
	if !umDe(efeito, "", "bom", "ruim") {
		return httpx.Invalido("diga se o gatilho foi bom ou ruim")
	}
	if !umDe(saiu, "", "mal", "medio", "bem") {
		return httpx.Invalido("diga se você se saiu mal, medio ou bem")
	}
	return nil
}

func texto(t string) (string, error) {
	if t = strings.TrimSpace(t); len([]rune(t)) > 500 {
		return "", httpx.Invalido("cada texto vai até 500 letras")
	}
	return t, nil
}

func (s *Service) junto(ctx context.Context, f func(*sql.Tx) error) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if err := f(tx); err != nil {
		return erro(err)
	}
	return tx.Commit()
}

func inserir(ctx context.Context, tx *sql.Tx, q string, v ...any) (uint64, error) {
	r, err := tx.ExecContext(ctx, q, v...)
	if err != nil {
		if strings.Contains(err.Error(), "Error 1452") {
			return 0, httpx.Invalido("o que você escolheu não existe mais. Atualize a tela")
		}
		return 0, err
	}
	n, err := r.LastInsertId()
	return uint64(n), err
}

// Gravar cria ou muda uma parada. A frequência, os gatilhos e os hábitos marcados
// entram nas tabelas deles; ao mudar, o que continua marcado mantém os detalhes.
func (s *Service) Gravar(ctx context.Context, in ParadaEntrada) (uint64, error) {
	saiu := ""
	if in.Saiu != nil {
		saiu = *in.Saiu
	}
	if err := conferir(in.Parte, in.Energia, in.Efeito, saiu); err != nil {
		return 0, err
	}
	if err := conferirMais(in.Medidas, in.Sentimentos, in.Frequencias); err != nil {
		return 0, err
	}
	for _, e := range in.Efeitos {
		if !umDe(e, "", "bom", "ruim") {
			return 0, httpx.Invalido("diga se o gatilho foi bom ou ruim")
		}
	}
	if _, ok := horarios.Parse(in.Data); !ok {
		return 0, httpx.Invalido("data inválida (use AAAA-MM-DD)")
	}
	if in.Data > horarios.Hoje() {
		return 0, httpx.Invalido("esse dia ainda não chegou")
	}
	if in.HoraMin != nil && (*in.HoraMin < 0 || *in.HoraMin >= 1440) {
		return 0, httpx.Invalido("hora inválida")
	}
	var err error
	if in.Nota, err = texto(in.Nota); err != nil {
		return 0, err
	}
	for _, p := range []*string{in.Espera, in.Diferente} {
		if p != nil {
			if *p, err = texto(*p); err != nil {
				return 0, err
			}
		}
	}
	in.Gatilhos, in.Habitos = semRepetir(in.Gatilhos), semRepetir(in.Habitos)
	if len(in.Gatilhos) > 20 || len(in.Habitos) > 20 {
		return 0, httpx.Invalido("são no máximo 20 gatilhos e 20 hábitos por vez")
	}
	var velha *Parada
	if in.ID > 0 {
		l, err := s.paradas(ctx, "p.id = ?", in.ID)
		if err != nil {
			return 0, err
		}
		if len(l) == 0 {
			return 0, httpx.NaoEncontrado("registro")
		}
		velha = &l[0]
	}
	if in.Frequencias != nil { // a principal continua a mesma enquanto estiver marcada
		in.Frequencias, in.FrequenciaID = semRepetir(in.Frequencias), 0
		if len(in.Frequencias) > 0 {
			in.FrequenciaID = in.Frequencias[0]
		}
		if velha != nil && contem(in.Frequencias, velha.FrequenciaID) {
			in.FrequenciaID = velha.FrequenciaID
		}
	}
	err = s.junto(ctx, func(tx *sql.Tx) error {
		if _, err := tx.ExecContext(ctx, `INSERT IGNORE INTO md_dias (data) VALUES (?)`, in.Data); err != nil {
			return err
		}
		// trava o dia: dois toques seguidos não criam dois inícios
		if _, err := tx.ExecContext(ctx, `SELECT 1 FROM md_dias WHERE data = ? FOR UPDATE`, in.Data); err != nil {
			return err
		}
		if in.Parte != "durante" {
			var n int
			if err := tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM md_paradas WHERE data = ? AND parte = ? AND id <> ?`, in.Data, in.Parte, in.ID).Scan(&n); err != nil {
				return err
			}
			if n > 0 {
				return httpx.Conflito("esse dia já tem o " + map[string]string{"inicio": "início", "fim": "fim"}[in.Parte] + ". Atualize a tela e mude o que já existe")
			}
		}
		for campo, p := range map[string]*string{"espera = ?": in.Espera, "diferente = ?": in.Diferente, "saiu = NULLIF(?, '')": in.Saiu} {
			if p != nil {
				if _, err := tx.ExecContext(ctx, `UPDATE md_dias SET `+campo+` WHERE data = ?`, *p, in.Data); err != nil {
					return err
				}
			}
		}
		if velha == nil {
			velha = &Parada{data: in.Data}
			if in.ID, err = inserir(ctx, tx, `INSERT INTO md_paradas SET data = ?, parte = ?`, in.Data, in.Parte); err != nil {
				return err
			}
		}
		momento := velha.MomentoID
		if in.FrequenciaID == 0 && momento > 0 {
			if _, err := tx.ExecContext(ctx, `DELETE FROM fr_momentos WHERE id = ?`, momento); err != nil {
				return err
			}
			momento = 0
		} else if in.FrequenciaID > 0 && momento > 0 {
			if _, err := inserir(ctx, tx, `UPDATE fr_momentos SET frequencia_id = ?, data = ?, hora_min = ? WHERE id = ?`, in.FrequenciaID, in.Data, in.HoraMin, momento); err != nil {
				return err
			}
		} else if in.FrequenciaID > 0 {
			if momento, err = inserir(ctx, tx, `INSERT INTO fr_momentos SET frequencia_id = ?, data = ?, hora_min = ?`, in.FrequenciaID, in.Data, in.HoraMin); err != nil {
				return err
			}
		}
		if _, err := tx.ExecContext(ctx, `UPDATE md_paradas SET data = ?, parte = ?, hora_min = ?, energia = NULLIF(?, 0), nota = ?, momento_id = NULLIF(?, 0) WHERE id = ?`,
			in.Data, in.Parte, in.HoraMin, in.Energia, in.Nota, momento, in.ID); err != nil {
			return err
		}
		if err := outrasFrequencias(ctx, tx, velha, in); err != nil {
			return err
		}
		if err := gravarMais(ctx, tx, "md_medidas", "md_sentimentos", "parada_id", in.ID, in.Medidas, in.Sentimentos); err != nil {
			return err
		}
		if err := s.gatilhos(ctx, tx, velha, in); err != nil {
			return err
		}
		return s.habitos(ctx, tx, velha, in)
	})
	return in.ID, err
}

func (s *Service) gatilhos(ctx context.Context, tx *sql.Tx, velha *Parada, in ParadaEntrada) error {
	conta := func(parte, nota string) string { // só durante o dia a nota conta o que o gatilho fez acontecer
		if parte == "durante" {
			return nota
		}
		return ""
	}
	tem := map[uint64]bool{}
	for _, l := range velha.Gatilhos {
		if !contem(in.Gatilhos, l.De) {
			if _, err := tx.ExecContext(ctx, `DELETE FROM gt_vezes WHERE id = ?`, l.ID); err != nil {
				return err
			}
			continue
		}
		tem[l.De] = true
		if _, err := tx.ExecContext(ctx, `UPDATE gt_vezes SET data = ?, hora_min = ?, aconteceu = IF(BINARY aconteceu = BINARY ?, ?, aconteceu) WHERE id = ?`,
			in.Data, in.HoraMin, conta(velha.Parte, velha.Nota), conta(in.Parte, in.Nota), l.ID); err != nil {
			return err
		}
		novo, muda := in.Efeito, in.Efeito != velha.Efeito
		if in.Efeitos != nil { // cada gatilho com o seu
			novo, muda = in.Efeitos[l.De], true
		}
		if muda {
			if _, err := tx.ExecContext(ctx, `UPDATE gt_vezes SET efeito = NULLIF(?, '') WHERE id = ?`, novo, l.ID); err != nil {
				return err
			}
		}
	}
	for _, g := range in.Gatilhos {
		if tem[g] {
			continue
		}
		efeito := in.Efeito
		if in.Efeitos != nil {
			efeito = in.Efeitos[g]
		}
		vez, err := inserir(ctx, tx, `INSERT INTO gt_vezes SET gatilho_id = ?, data = ?, hora_min = ?, efeito = NULLIF(?, ''), aconteceu = ?`, g, in.Data, in.HoraMin, efeito, conta(in.Parte, in.Nota))
		if err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, `INSERT INTO md_parada_gatilhos (parada_id, vez_id) VALUES (?, ?)`, in.ID, vez); err != nil {
			return err
		}
	}
	return nil
}

func (s *Service) habitos(ctx context.Context, tx *sql.Tx, velha *Parada, in ParadaEntrada) error {
	tem := map[uint64]bool{}
	for _, l := range velha.Habitos {
		fica := contem(in.Habitos, l.De)
		switch {
		case fica && l.criado:
			if err := s.hab.ParadaMover(ctx, tx, l.De, l.ID, velha.data, in.Data, in.HoraMin); err != nil {
				return err
			}
			tem[l.De] = true
		case fica && velha.data == in.Data:
			tem[l.De] = true
		default: // saiu, ou o dia mudou e o registro não era desta parada
			if _, err := tx.ExecContext(ctx, `DELETE FROM md_parada_habitos WHERE parada_id = ? AND registro_id = ?`, in.ID, l.ID); err != nil {
				return err
			}
			if l.criado {
				if err := s.soltar(ctx, tx, l, velha.data); err != nil {
					return err
				}
			}
		}
	}
	for _, h := range in.Habitos {
		if tem[h] {
			continue
		}
		reg, criado, err := s.hab.ParadaRegistrar(ctx, tx, h, in.Data, in.HoraMin)
		if err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, `INSERT INTO md_parada_habitos (parada_id, registro_id, criado) VALUES (?, ?, ?)`, in.ID, reg, criado); err != nil {
			return err
		}
	}
	return nil
}

// soltar apaga o registro criado por uma parada, a não ser que outra parada do dia também o use:
// nesse caso ele passa a ser dela.
func (s *Service) soltar(ctx context.Context, tx *sql.Tx, l Ligacao, data string) error {
	r, err := tx.ExecContext(ctx, `UPDATE md_parada_habitos SET criado = 1 WHERE registro_id = ? LIMIT 1`, l.ID)
	if err != nil {
		return err
	}
	if n, _ := r.RowsAffected(); n > 0 {
		return nil
	}
	return s.hab.ParadaApagar(ctx, tx, l.De, l.ID, data)
}

func contem(l []uint64, x uint64) bool {
	for _, y := range l {
		if x == y {
			return true
		}
	}
	return false
}

// Apagar tira a parada e o que ela marcou na frequência, nos gatilhos e nos hábitos.
func (s *Service) Apagar(ctx context.Context, id uint64) error {
	l, err := s.paradas(ctx, "p.id = ?", id)
	if err != nil {
		return err
	}
	if len(l) == 0 {
		return httpx.NaoEncontrado("registro")
	}
	p := &l[0]
	return s.junto(ctx, func(tx *sql.Tx) error {
		vazia := ParadaEntrada{ID: id, Data: p.data, Parte: p.Parte}
		if err := s.gatilhos(ctx, tx, p, vazia); err != nil {
			return err
		}
		if err := s.habitos(ctx, tx, p, vazia); err != nil {
			return err
		}
		for _, m := range append([]uint64{p.MomentoID}, p.Momentos...) {
			if _, err := tx.ExecContext(ctx, `DELETE FROM fr_momentos WHERE id = ?`, m); err != nil {
				return err
			}
		}
		// o que o cabeçalho guardou nesta parte sai junto
		limpa := map[string]string{"inicio": `UPDATE md_dias SET espera = '' WHERE data = ?`, "fim": `UPDATE md_dias SET saiu = NULL, diferente = '' WHERE data = ?`}
		if q := limpa[p.Parte]; q != "" {
			if _, err := tx.ExecContext(ctx, q, p.data); err != nil {
				return err
			}
		}
		_, err := tx.ExecContext(ctx, `DELETE FROM md_paradas WHERE id = ?`, id)
		return err
	})
}

func (s *Service) GravarModelo(ctx context.Context, id uint64, in Modelo) (uint64, error) {
	in.Nome = strings.Join(strings.Fields(in.Nome), " ")
	if in.Nome == "" || len([]rune(in.Nome)) > 60 {
		return 0, httpx.Invalido("dê um nome ao modelo (até 60 letras)")
	}
	if err := conferir(in.Parte, in.Energia, in.Efeito, in.Saiu); err != nil {
		return 0, err
	}
	if err := conferirMais(in.Medidas, in.Sentimentos, in.Frequencias); err != nil {
		return 0, err
	}
	if in.Frequencias != nil {
		in.Frequencias, in.FrequenciaID = semRepetir(in.Frequencias), 0
		if len(in.Frequencias) > 0 {
			in.FrequenciaID = in.Frequencias[0]
		}
	}
	err := s.junto(ctx, func(tx *sql.Tx) error {
		var n int
		if err := tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM md_modelos WHERE nome = ? AND parte = ? AND id <> ?`, in.Nome, in.Parte, id).Scan(&n); err != nil {
			return err
		}
		if n > 0 {
			return httpx.Conflito("você já tem um modelo com esse nome nessa parte do dia")
		}
		const campos = ` SET nome = ?, parte = ?, energia = NULLIF(?, 0), frequencia_id = NULLIF(?, 0), efeito = NULLIF(?, ''), saiu = NULLIF(?, '')`
		v := []any{in.Nome, in.Parte, in.Energia, in.FrequenciaID, in.Efeito, in.Saiu}
		var err error
		if id == 0 {
			if id, err = inserir(ctx, tx, `INSERT INTO md_modelos`+campos, v...); err != nil {
				return err
			}
		} else {
			if err := tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM md_modelos WHERE id = ?`, id).Scan(&n); err != nil {
				return err
			}
			if n == 0 {
				return httpx.NaoEncontrado("modelo")
			}
			if _, err := inserir(ctx, tx, `UPDATE md_modelos`+campos+` WHERE id = ?`, append(v, id)...); err != nil {
				return err
			}
		}
		if err := gravarMais(ctx, tx, "md_modelo_medidas", "md_modelo_sentimentos", "modelo_id", id, in.Medidas, in.Sentimentos); err != nil {
			return err
		}
		type lista struct {
			tabela, coluna string
			l              []uint64
		}
		listas := []lista{{"md_modelo_gatilhos", "gatilho_id", in.Gatilhos}, {"md_modelo_habitos", "habito_id", in.Habitos}}
		if in.Frequencias != nil {
			listas = append(listas, lista{"md_modelo_frequencias", "frequencia_id", in.Frequencias})
		}
		for _, x := range listas {
			if _, err := tx.ExecContext(ctx, `DELETE FROM `+x.tabela+` WHERE modelo_id = ?`, id); err != nil {
				return err
			}
			for _, y := range semRepetir(x.l) {
				if _, err := inserir(ctx, tx, `INSERT INTO `+x.tabela+` (modelo_id, `+x.coluna+`) VALUES (?, ?)`, id, y); err != nil {
					return err
				}
			}
		}
		return nil
	})
	return id, err
}

func (s *Service) ApagarModelo(ctx context.Context, id uint64) error {
	r, err := s.db.ExecContext(ctx, `DELETE FROM md_modelos WHERE id = ?`, id)
	if err != nil {
		return erro(err)
	}
	if n, _ := r.RowsAffected(); n == 0 {
		return httpx.NaoEncontrado("modelo")
	}
	return nil
}
