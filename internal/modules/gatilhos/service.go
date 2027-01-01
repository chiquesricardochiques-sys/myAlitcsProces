package gatilhos

import (
	"context"
	"database/sql"
	"strings"

	"gestor-api/internal/horarios"
	"gestor-api/internal/httpx"
)

type Entrada struct {
	Nome    string   `json:"nome"`
	Tipo    string   `json:"tipo"`    // vi | ouvi | senti | lugar | pessoa | outro
	Onde    string   `json:"onde"`    // onde ele costuma surgir
	Habitos []uint64 `json:"habitos"` // os hábitos que ele puxa
	Plano   *string  `json:"plano"`   // quando ele aparecer, eu vou... Sem o campo, fica como está
}

type Vez struct {
	ID          uint64   `json:"id"`
	Data        string   `json:"data"`
	HoraMin     *int     `json:"hora_min"`
	Efeito      string   `json:"efeito"` // bom | ruim | vazio = não disse
	Pensei      string   `json:"pensei"`
	Aconteceu   string   `json:"aconteceu"`
	Sentimentos []string `json:"sentimentos"`
}

type Gatilho struct {
	ID uint64 `json:"id"`
	Entrada
	Vezes []Vez `json:"vezes"` // da mais nova para a mais velha
}

type Service struct{ db *sql.DB }

func NewService(db *sql.DB) *Service { return &Service{db: db} }

func erro(err error) error {
	if err != nil && strings.Contains(err.Error(), "Error 1146") {
		return &httpx.Erro{Status: 503, Msg: "falta rodar o 7-dia-completo.sql no banco (depois do 3-habitos-e-meu-dia.sql)"}
	}
	return err
}

func (s *Service) ler(ctx context.Context, f func(*sql.Rows) error, q string) error {
	rows, err := s.db.QueryContext(ctx, q)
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

func (s *Service) Listar(ctx context.Context) ([]Gatilho, error) {
	out, pos := []Gatilho{}, map[uint64]int{}
	err := s.ler(ctx, func(r *sql.Rows) error {
		plano := ""
		g := Gatilho{Entrada: Entrada{Habitos: []uint64{}, Plano: &plano}, Vezes: []Vez{}}
		err := r.Scan(&g.ID, &g.Nome, &g.Tipo, &g.Onde, &plano)
		pos[g.ID] = len(out)
		out = append(out, g)
		return err
	}, `SELECT g.id, g.nome, g.tipo, g.onde, COALESCE(p.plano, '') FROM gt_gatilhos g LEFT JOIN gt_planos p ON p.gatilho_id = g.id ORDER BY g.id`)
	if err != nil {
		return nil, err
	}
	err = s.ler(ctx, func(r *sql.Rows) error {
		var g, h uint64
		if err := r.Scan(&g, &h); err != nil {
			return err
		}
		if i, ok := pos[g]; ok {
			out[i].Habitos = append(out[i].Habitos, h)
		}
		return nil
	}, `SELECT gatilho_id, habito_id FROM gt_gatilho_habitos ORDER BY habito_id`)
	if err != nil {
		return nil, err
	}
	sent := map[uint64][]string{}
	err = s.ler(ctx, func(r *sql.Rows) error {
		var v uint64
		var n string
		err := r.Scan(&v, &n)
		sent[v] = append(sent[v], n)
		return err
	}, `SELECT vez_id, nome FROM gt_vez_sentimentos ORDER BY nome`)
	if err != nil {
		return nil, err
	}
	err = s.ler(ctx, func(r *sql.Rows) error {
		var g uint64
		var hora sql.NullInt64
		v := Vez{Sentimentos: []string{}}
		if err := r.Scan(&g, &v.ID, &v.Data, &hora, &v.Efeito, &v.Pensei, &v.Aconteceu); err != nil {
			return err
		}
		if hora.Valid {
			n := int(hora.Int64)
			v.HoraMin = &n
		}
		v.Sentimentos = append(v.Sentimentos, sent[v.ID]...)
		if i, ok := pos[g]; ok {
			out[i].Vezes = append(out[i].Vezes, v)
		}
		return nil
	}, `SELECT gatilho_id, id, DATE_FORMAT(data, '%Y-%m-%d'), hora_min, COALESCE(efeito, ''), pensei, aconteceu FROM gt_vezes ORDER BY data DESC, hora_min DESC, id DESC`)
	return out, err
}

func (s *Service) existe(ctx context.Context, id uint64) error {
	var n int
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM gt_gatilhos WHERE id = ?`, id).Scan(&n); err != nil {
		return erro(err)
	}
	if n == 0 {
		return httpx.NaoEncontrado("gatilho")
	}
	return nil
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

// id 0 = novo.
func (s *Service) Gravar(ctx context.Context, id uint64, in Entrada) (uint64, error) {
	in.Nome = strings.Join(strings.Fields(in.Nome), " ")
	if in.Nome == "" || len([]rune(in.Nome)) > 200 {
		return 0, httpx.Invalido("diga o que foi (até 200 letras)")
	}
	in.Onde = strings.TrimSpace(in.Onde)
	if len([]rune(in.Onde)) > 500 {
		return 0, httpx.Invalido("onde ele surge vai até 500 letras")
	}
	if in.Plano != nil {
		if *in.Plano = strings.TrimSpace(*in.Plano); len([]rune(*in.Plano)) > 300 {
			return 0, httpx.Invalido("o que fazer quando ele aparecer vai até 300 letras")
		}
	}
	switch in.Tipo {
	case "":
		in.Tipo = "outro"
	case "vi", "ouvi", "senti", "lugar", "pessoa", "outro":
	default:
		return 0, httpx.Invalido("tipo inválido")
	}
	if id > 0 {
		if err := s.existe(ctx, id); err != nil {
			return 0, err
		}
	}
	err := s.junto(ctx, func(tx *sql.Tx) error {
		var n int
		if err := tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM gt_gatilhos WHERE nome = ? AND id <> ?`, in.Nome, id).Scan(&n); err != nil {
			return err
		}
		if n > 0 {
			return httpx.Conflito("você já tem um gatilho com esse nome")
		}
		if id == 0 {
			r, err := tx.ExecContext(ctx, `INSERT INTO gt_gatilhos (nome, tipo, onde) VALUES (?, ?, ?)`, in.Nome, in.Tipo, in.Onde)
			if err != nil {
				return err
			}
			novo, err := r.LastInsertId()
			if err != nil {
				return err
			}
			id = uint64(novo)
		} else if _, err := tx.ExecContext(ctx, `UPDATE gt_gatilhos SET nome = ?, tipo = ?, onde = ? WHERE id = ?`, in.Nome, in.Tipo, in.Onde, id); err != nil {
			return err
		}
		if in.Plano != nil {
			q, v := `DELETE FROM gt_planos WHERE gatilho_id = ?`, []any{id}
			if *in.Plano != "" {
				q, v = `REPLACE INTO gt_planos (gatilho_id, plano) VALUES (?, ?)`, append(v, *in.Plano)
			}
			if _, err := tx.ExecContext(ctx, q, v...); err != nil {
				return err
			}
		}
		if _, err := tx.ExecContext(ctx, `DELETE FROM gt_gatilho_habitos WHERE gatilho_id = ?`, id); err != nil {
			return err
		}
		for _, h := range in.Habitos { // hábito que não existe mais é ignorado
			if _, err := tx.ExecContext(ctx, `INSERT IGNORE INTO gt_gatilho_habitos (gatilho_id, habito_id) SELECT ?, id FROM hb_habitos WHERE id = ?`, id, h); err != nil {
				return err
			}
		}
		return nil
	})
	return id, err
}

func (s *Service) Anotar(ctx context.Context, id uint64, in Vez) (uint64, error) {
	if err := s.existe(ctx, id); err != nil {
		return 0, err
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
	if in.Efeito != "" && in.Efeito != "bom" && in.Efeito != "ruim" {
		return 0, httpx.Invalido("diga se foi bom ou ruim")
	}
	in.Pensei, in.Aconteceu = strings.TrimSpace(in.Pensei), strings.TrimSpace(in.Aconteceu)
	if len([]rune(in.Pensei)) > 500 || len([]rune(in.Aconteceu)) > 500 {
		return 0, httpx.Invalido("cada texto vai até 500 letras")
	}
	if len(in.Sentimentos) > 20 {
		return 0, httpx.Invalido("são no máximo 20 sentimentos por vez")
	}
	for i, x := range in.Sentimentos {
		in.Sentimentos[i] = strings.Join(strings.Fields(x), " ")
		if n := len([]rune(in.Sentimentos[i])); n == 0 || n > 40 {
			return 0, httpx.Invalido("cada sentimento vai até 40 letras")
		}
	}
	err := s.junto(ctx, func(tx *sql.Tx) error {
		const campos = ` SET data = ?, hora_min = ?, efeito = NULLIF(?, ''), pensei = ?, aconteceu = ?, gatilho_id = ?`
		v := []any{in.Data, in.HoraMin, in.Efeito, in.Pensei, in.Aconteceu, id}
		if in.ID == 0 {
			r, err := tx.ExecContext(ctx, `INSERT INTO gt_vezes`+campos, v...)
			if err != nil {
				return err
			}
			n, err := r.LastInsertId()
			if err != nil {
				return err
			}
			in.ID = uint64(n)
		} else {
			var n int
			if err := tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM gt_vezes WHERE id = ? AND gatilho_id = ?`, in.ID, id).Scan(&n); err != nil {
				return err
			}
			if n == 0 {
				return httpx.NaoEncontrado("registro")
			}
			if _, err := tx.ExecContext(ctx, `UPDATE gt_vezes`+campos+` WHERE id = ?`, append(v, in.ID)...); err != nil {
				return err
			}
		}
		if _, err := tx.ExecContext(ctx, `DELETE FROM gt_vez_sentimentos WHERE vez_id = ?`, in.ID); err != nil {
			return err
		}
		for _, x := range in.Sentimentos { // IGNORE: para o banco, "Tedio" e "Tédio" são a mesma coisa
			if _, err := tx.ExecContext(ctx, `INSERT IGNORE INTO gt_vez_sentimentos (vez_id, nome) VALUES (?, ?)`, in.ID, x); err != nil {
				return err
			}
		}
		return nil
	})
	return in.ID, err
}

// tabela vem sempre do próprio código.
func (s *Service) Excluir(ctx context.Context, tabela string, id uint64, oque string) error {
	r, err := s.db.ExecContext(ctx, `DELETE FROM `+tabela+` WHERE id = ?`, id)
	if err != nil {
		return erro(err)
	}
	if n, _ := r.RowsAffected(); n == 0 {
		return httpx.NaoEncontrado(oque)
	}
	return nil
}
