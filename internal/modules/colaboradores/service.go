package colaboradores

import (
	"context"
	"database/sql"
	"fmt"
	"strings"

	"gestor-api/internal/httpx"
)

type Entrada struct {
	Nome        string `json:"nome"`
	Funcao      string `json:"funcao"` // o que a pessoa faz
	Tipo        string `json:"tipo"`
	Telefone    string `json:"telefone"`
	Email       string `json:"email"`
	Ajuda       string `json:"ajuda"` // em que ela ajuda você
	Observacoes string `json:"observacoes"`
	Ativo       bool   `json:"ativo"` // false = não está mais com você
}

type Colaborador struct {
	ID uint64 `json:"id"`
	Entrada
}

type Cadastrados struct {
	Novos []uint64 `json:"novos"`
	JaTem []string `json:"ja_tem"` // nomes que já estavam no cadastro
}

type Service struct{ db *sql.DB }

func NewService(db *sql.DB) *Service { return &Service{db: db} }

func erro(err error) error {
	if err != nil && strings.Contains(err.Error(), "Error 1146") {
		return &httpx.Erro{Status: 503, Msg: "falta rodar o 5-colaboradores.sql no banco"}
	}
	return err
}

func limpo(s string) string { return strings.Join(strings.Fields(s), " ") }

func (e *Entrada) conferir() error {
	e.Nome, e.Funcao, e.Tipo = limpo(e.Nome), limpo(e.Funcao), limpo(e.Tipo)
	e.Telefone, e.Email = limpo(e.Telefone), strings.TrimSpace(e.Email)
	e.Ajuda, e.Observacoes = strings.TrimSpace(e.Ajuda), strings.TrimSpace(e.Observacoes)
	if e.Nome == "" {
		return httpx.Invalido("diga o nome do colaborador")
	}
	for _, x := range []struct {
		campo, valor string
		max          int
	}{{"o nome", e.Nome, 120}, {"a função", e.Funcao, 120}, {"o tipo", e.Tipo, 40}, {"o telefone", e.Telefone, 40},
		{"o e-mail", e.Email, 150}, {"em que ajuda", e.Ajuda, 500}, {"a observação", e.Observacoes, 1000}} {
		if len([]rune(x.valor)) > x.max {
			return httpx.Invalido(fmt.Sprintf("%s vai até %d letras", x.campo, x.max))
		}
	}
	if e.Email != "" && (!strings.Contains(e.Email, "@") || strings.ContainsAny(e.Email, " \t\r\n")) {
		return httpx.Invalido("e-mail inválido")
	}
	return nil
}

func (s *Service) Listar(ctx context.Context) ([]Colaborador, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT id, nome, funcao, tipo, telefone, email, ajuda, observacoes, ativo
		FROM cb_colaboradores ORDER BY nome, id`)
	if err != nil {
		return nil, erro(err)
	}
	defer rows.Close()
	out := []Colaborador{}
	for rows.Next() {
		var x Colaborador
		if err := rows.Scan(&x.ID, &x.Nome, &x.Funcao, &x.Tipo, &x.Telefone, &x.Email, &x.Ajuda, &x.Observacoes, &x.Ativo); err != nil {
			return nil, err
		}
		out = append(out, x)
	}
	return out, rows.Err()
}

// id 0 = novo.
func (s *Service) Gravar(ctx context.Context, id uint64, in Entrada) (uint64, error) {
	if err := in.conferir(); err != nil {
		return 0, err
	}
	const campos = ` SET nome = ?, funcao = ?, tipo = ?, telefone = ?, email = ?, ajuda = ?, observacoes = ?, ativo = ?`
	v := []any{in.Nome, in.Funcao, in.Tipo, in.Telefone, in.Email, in.Ajuda, in.Observacoes, in.Ativo}
	if id == 0 {
		r, err := s.db.ExecContext(ctx, `INSERT INTO cb_colaboradores`+campos, v...)
		if err != nil {
			return 0, erro(err)
		}
		n, err := r.LastInsertId()
		return uint64(n), err
	}
	var n int // o MySQL pode contar 0 linhas quando nada mudou, então confere antes
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM cb_colaboradores WHERE id = ?`, id).Scan(&n); err != nil {
		return 0, erro(err)
	}
	if n == 0 {
		return 0, httpx.NaoEncontrado("colaborador")
	}
	_, err := s.db.ExecContext(ctx, `UPDATE cb_colaboradores`+campos+` WHERE id = ?`, append(v, id)...)
	return id, erro(err)
}

// Varios cadastra só pelos nomes, tudo ou nada. Quem já está no cadastro fica como está.
func (s *Service) Varios(ctx context.Context, nomes []string) (Cadastrados, error) {
	out := Cadastrados{Novos: []uint64{}, JaTem: []string{}}
	if len(nomes) == 0 || len(nomes) > 100 {
		return out, httpx.Invalido("mande de 1 a 100 nomes por vez")
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return out, err
	}
	defer tx.Rollback()
	for _, n := range nomes {
		e := Entrada{Nome: n}
		if err := e.conferir(); err != nil {
			return out, err
		}
		var ja int // o banco compara: "José" e "jose" são o mesmo
		if err := tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM cb_colaboradores WHERE nome = ?`, e.Nome).Scan(&ja); err != nil {
			return out, erro(err)
		}
		if ja > 0 {
			out.JaTem = append(out.JaTem, e.Nome)
			continue
		}
		r, err := tx.ExecContext(ctx, `INSERT INTO cb_colaboradores (nome) VALUES (?)`, e.Nome)
		if err != nil {
			return out, erro(err)
		}
		id, err := r.LastInsertId()
		if err != nil {
			return out, err
		}
		out.Novos = append(out.Novos, uint64(id))
	}
	return out, tx.Commit()
}

func (s *Service) Excluir(ctx context.Context, id uint64) error {
	r, err := s.db.ExecContext(ctx, `DELETE FROM cb_colaboradores WHERE id = ?`, id)
	if err != nil {
		return erro(err)
	}
	if n, _ := r.RowsAffected(); n == 0 {
		return httpx.NaoEncontrado("colaborador")
	}
	return nil
}
