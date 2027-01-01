package recursos

import (
	"context"
	"database/sql"
	"fmt"
	"strings"

	"gestor-api/internal/horarios"
	"gestor-api/internal/httpx"
)

type Nivel struct {
	Data  string `json:"data"`
	Nivel int    `json:"nivel"` // de 1 (não atende) a 5 (ótimo)
}

type Entrada struct {
	Nome       string `json:"nome"`
	Tipo       string `json:"tipo"`
	Quantidade int    `json:"quantidade"`
	Uso        string `json:"uso"`   // sempre | as_vezes | parado | vazio = não disse
	Serve      string `json:"serve"` // para que você usa
	Falta      string `json:"falta"` // o que falta para subir de nível
	Nivel      *Nivel `json:"nivel"` // opcional: grava junto com o cadastro
}

type Recurso struct {
	ID         uint64  `json:"id"`
	Nome       string  `json:"nome"`
	Tipo       string  `json:"tipo"`
	Quantidade int     `json:"quantidade"`
	Uso        string  `json:"uso"`
	Serve      string  `json:"serve"`
	Falta      string  `json:"falta"`
	Niveis     []Nivel `json:"niveis"` // do mais velho para o mais novo
}

type Cadastrados struct {
	Novos []uint64 `json:"novos"`
	JaTem []string `json:"ja_tem"` // nomes que já estavam no cadastro
}

type Service struct{ db *sql.DB }

func NewService(db *sql.DB) *Service { return &Service{db: db} }

func erro(err error) error {
	switch {
	case err == nil:
		return nil
	case strings.Contains(err.Error(), "Error 1146"):
		return &httpx.Erro{Status: 503, Msg: "falta rodar o 4-recursos.sql no banco"}
	case strings.Contains(err.Error(), "Error 1062"):
		return httpx.Conflito("você já tem um recurso com esse nome")
	}
	return err
}

func limpo(s string) string { return strings.Join(strings.Fields(s), " ") }

func nome(s string) (string, error) {
	s = limpo(s)
	if n := len([]rune(s)); n == 0 || n > 120 {
		return "", httpx.Invalido("diga o nome do recurso (até 120 letras)")
	}
	return s, nil
}

func (e *Entrada) conferir() (err error) {
	if e.Nome, err = nome(e.Nome); err != nil {
		return err
	}
	e.Tipo, e.Serve, e.Falta = limpo(e.Tipo), strings.TrimSpace(e.Serve), strings.TrimSpace(e.Falta)
	if len([]rune(e.Tipo)) > 40 {
		return httpx.Invalido("o tipo vai até 40 letras")
	}
	if len([]rune(e.Serve)) > 500 || len([]rune(e.Falta)) > 500 {
		return httpx.Invalido("cada texto vai até 500 letras")
	}
	if e.Quantidade == 0 {
		e.Quantidade = 1
	}
	if e.Quantidade < 1 || e.Quantidade > 9999 {
		return httpx.Invalido("a quantidade vai de 1 a 9999")
	}
	switch e.Uso {
	case "", "sempre", "as_vezes", "parado":
	default:
		return httpx.Invalido("uso inválido")
	}
	if e.Nivel != nil {
		return e.Nivel.conferir(1)
	}
	return nil
}

func (n Nivel) conferir(menor int) error {
	if n.Nivel < menor || n.Nivel > 5 {
		return httpx.Invalido(fmt.Sprintf("o nível vai de %d a 5", menor))
	}
	if _, ok := horarios.Parse(n.Data); !ok {
		return httpx.Invalido("data inválida (use AAAA-MM-DD)")
	}
	if n.Data > horarios.Hoje() {
		return httpx.Invalido("esse dia ainda não chegou")
	}
	return nil
}

func (s *Service) Listar(ctx context.Context) ([]Recurso, error) {
	out, pos := []Recurso{}, map[uint64]int{}
	err := s.ler(ctx, func(r *sql.Rows) error {
		x := Recurso{Niveis: []Nivel{}}
		err := r.Scan(&x.ID, &x.Nome, &x.Tipo, &x.Quantidade, &x.Uso, &x.Serve, &x.Falta)
		pos[x.ID] = len(out)
		out = append(out, x)
		return err
	}, `SELECT id, nome, tipo, quantidade, COALESCE(uso, ''), serve, falta FROM rc_recursos ORDER BY nome, id`)
	if err != nil {
		return nil, err
	}
	err = s.ler(ctx, func(r *sql.Rows) error {
		var id uint64
		var n Nivel
		if err := r.Scan(&id, &n.Data, &n.Nivel); err != nil {
			return err
		}
		if i, ok := pos[id]; ok {
			out[i].Niveis = append(out[i].Niveis, n)
		}
		return nil
	}, `SELECT recurso_id, DATE_FORMAT(data, '%Y-%m-%d'), nivel FROM rc_niveis ORDER BY data`)
	return out, err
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
	if err := in.conferir(); err != nil {
		return 0, err
	}
	err := s.junto(ctx, func(tx *sql.Tx) error {
		const campos = ` SET nome = ?, tipo = ?, quantidade = ?, uso = NULLIF(?, ''), serve = ?, falta = ?`
		v := []any{in.Nome, in.Tipo, in.Quantidade, in.Uso, in.Serve, in.Falta}
		if id == 0 {
			r, err := tx.ExecContext(ctx, `INSERT INTO rc_recursos`+campos, v...)
			if err != nil {
				return err
			}
			n, err := r.LastInsertId()
			if err != nil {
				return err
			}
			id = uint64(n)
		} else {
			if err := existe(ctx, tx, id); err != nil {
				return err
			}
			if _, err := tx.ExecContext(ctx, `UPDATE rc_recursos`+campos+` WHERE id = ?`, append(v, id)...); err != nil {
				return err
			}
		}
		if in.Nivel != nil {
			return marcar(ctx, tx, id, *in.Nivel)
		}
		return nil
	})
	return id, err
}

// Varios cadastra só pelos nomes. O que já existe fica como está.
func (s *Service) Varios(ctx context.Context, nomes []string) (Cadastrados, error) {
	out := Cadastrados{Novos: []uint64{}, JaTem: []string{}}
	if len(nomes) == 0 || len(nomes) > 100 {
		return out, httpx.Invalido("mande de 1 a 100 recursos por vez")
	}
	for i := range nomes {
		n, err := nome(nomes[i])
		if err != nil {
			return out, err
		}
		nomes[i] = n
	}
	err := s.junto(ctx, func(tx *sql.Tx) error {
		for _, n := range nomes {
			var ja int // o banco compara: "Microfone" e "microfone" são o mesmo
			if err := tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM rc_recursos WHERE nome = ?`, n).Scan(&ja); err != nil {
				return err
			}
			if ja > 0 {
				out.JaTem = append(out.JaTem, n)
				continue
			}
			r, err := tx.ExecContext(ctx, `INSERT INTO rc_recursos (nome) VALUES (?)`, n)
			if err != nil {
				return err
			}
			id, err := r.LastInsertId()
			if err != nil {
				return err
			}
			out.Novos = append(out.Novos, uint64(id))
		}
		return nil
	})
	return out, err
}

func existe(ctx context.Context, tx *sql.Tx, id uint64) error {
	var n int
	if err := tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM rc_recursos WHERE id = ?`, id).Scan(&n); err != nil {
		return err
	}
	if n == 0 {
		return httpx.NaoEncontrado("recurso")
	}
	return nil
}

func marcar(ctx context.Context, tx *sql.Tx, id uint64, n Nivel) error {
	if n.Nivel == 0 {
		_, err := tx.ExecContext(ctx, `DELETE FROM rc_niveis WHERE recurso_id = ? AND data = ?`, id, n.Data)
		return err
	}
	_, err := tx.ExecContext(ctx, `REPLACE INTO rc_niveis (recurso_id, data, nivel) VALUES (?, ?, ?)`, id, n.Data, n.Nivel)
	return err
}

func (s *Service) Marcar(ctx context.Context, id uint64, n Nivel) error {
	if err := n.conferir(0); err != nil {
		return err
	}
	return s.junto(ctx, func(tx *sql.Tx) error {
		if err := existe(ctx, tx, id); err != nil {
			return err
		}
		return marcar(ctx, tx, id, n)
	})
}

func (s *Service) Excluir(ctx context.Context, id uint64) error {
	r, err := s.db.ExecContext(ctx, `DELETE FROM rc_recursos WHERE id = ?`, id)
	if err != nil {
		return erro(err)
	}
	if n, _ := r.RowsAffected(); n == 0 {
		return httpx.NaoEncontrado("recurso")
	}
	return nil
}
