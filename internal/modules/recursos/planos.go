package recursos

import (
	"context"
	"database/sql"
	"strings"

	"gestor-api/internal/horarios"
	"gestor-api/internal/httpx"
)

type Passo struct {
	Texto string `json:"texto"`
	Feito bool   `json:"feito"`
}

type Opcao struct { // um lugar onde você procurou
	Onde      string   `json:"onde"`
	Preco     *float64 `json:"preco"`
	Link      string   `json:"link"`
	Nota      string   `json:"nota"`
	Escolhida bool     `json:"escolhida"`
}

type Plano struct {
	ID         uint64   `json:"id"`
	RecursoID  uint64   `json:"recurso_id"` // 0 = algo que você ainda não tem
	Modo       string   `json:"modo"`       // trocar | completar
	Nome       string   `json:"nome"`       // vazio = ainda vai escolher
	Melhora    string   `json:"melhora"`
	Precisa    string   `json:"precisa"`
	NivelAlvo  int      `json:"nivel_alvo"`
	Prazo      string   `json:"prazo"`
	Limite     *float64 `json:"limite"`
	CompradoEm string   `json:"comprado_em"` // só leitura: quem grava é Comprar
	Passos     []Passo  `json:"passos"`
	Opcoes     []Opcao  `json:"opcoes"`
}

func precoCerto(p *float64) bool { return p == nil || (*p >= 0 && *p < 1e9) }

func (p *Plano) conferir() error {
	p.Nome, p.Melhora, p.Precisa = limpo(p.Nome), strings.TrimSpace(p.Melhora), strings.TrimSpace(p.Precisa)
	if len([]rune(p.Nome)) > 120 {
		return httpx.Invalido("o nome vai até 120 letras")
	}
	if len([]rune(p.Melhora)) > 500 || len([]rune(p.Precisa)) > 500 {
		return httpx.Invalido("cada texto vai até 500 letras")
	}
	if p.RecursoID == 0 && p.Nome == "" {
		return httpx.Invalido("diga o que você quer comprar ou qual recurso quer evoluir")
	}
	if p.Modo == "" || p.RecursoID == 0 {
		p.Modo = "trocar"
	}
	if p.Modo != "trocar" && p.Modo != "completar" {
		return httpx.Invalido("modo inválido")
	}
	if p.NivelAlvo < 1 || p.NivelAlvo > 5 {
		return httpx.Invalido("o nível vai de 1 a 5")
	}
	if p.Prazo != "" {
		if _, ok := horarios.Parse(p.Prazo); !ok {
			return httpx.Invalido("prazo inválido (use AAAA-MM-DD)")
		}
	}
	if !precoCerto(p.Limite) {
		return httpx.Invalido("valor inválido")
	}
	if len(p.Passos) > 50 || len(p.Opcoes) > 50 {
		return httpx.Invalido("são no máximo 50 passos e 50 lugares")
	}
	for i := range p.Passos {
		x := &p.Passos[i]
		x.Texto = limpo(x.Texto)
		if n := len([]rune(x.Texto)); n == 0 || n > 200 {
			return httpx.Invalido("cada passo vai de 1 a 200 letras")
		}
	}
	escolhidas := 0
	for i := range p.Opcoes {
		x := &p.Opcoes[i]
		x.Onde, x.Link, x.Nota = limpo(x.Onde), strings.TrimSpace(x.Link), strings.TrimSpace(x.Nota)
		if n := len([]rune(x.Onde)); n == 0 || n > 120 {
			return httpx.Invalido("diga onde você achou (até 120 letras)")
		}
		if len([]rune(x.Link)) > 1000 || len([]rune(x.Nota)) > 300 {
			return httpx.Invalido("o link vai até 1000 letras e a observação até 300")
		}
		if !precoCerto(x.Preco) {
			return httpx.Invalido("preço inválido")
		}
		if x.Escolhida {
			escolhidas++
		}
	}
	if escolhidas > 1 {
		return httpx.Invalido("escolha um lugar só")
	}
	return nil
}

func valor(n sql.NullFloat64) *float64 {
	if !n.Valid {
		return nil
	}
	return &n.Float64
}

func (s *Service) Planos(ctx context.Context) ([]Plano, error) {
	out, pos := []Plano{}, map[uint64]int{}
	err := s.ler(ctx, func(r *sql.Rows) error {
		p := Plano{Passos: []Passo{}, Opcoes: []Opcao{}}
		var lim sql.NullFloat64
		err := r.Scan(&p.ID, &p.RecursoID, &p.Modo, &p.Nome, &p.Melhora, &p.Precisa, &p.NivelAlvo, &p.Prazo, &lim, &p.CompradoEm)
		p.Limite = valor(lim)
		pos[p.ID] = len(out)
		out = append(out, p)
		return err
	}, `SELECT id, COALESCE(recurso_id, 0), modo, nome, melhora, precisa, nivel_alvo, COALESCE(DATE_FORMAT(prazo, '%Y-%m-%d'), ''), limite,
	           COALESCE(DATE_FORMAT(comprado_em, '%Y-%m-%d'), '') FROM rc_planos ORDER BY prazo IS NULL, prazo, id`)
	if err != nil {
		return nil, err
	}
	err = s.ler(ctx, func(r *sql.Rows) error {
		var id uint64
		var x Passo
		if err := r.Scan(&id, &x.Texto, &x.Feito); err != nil {
			return err
		}
		if i, ok := pos[id]; ok {
			out[i].Passos = append(out[i].Passos, x)
		}
		return nil
	}, `SELECT plano_id, texto, feito FROM rc_passos ORDER BY plano_id, ordem`)
	if err != nil {
		return nil, err
	}
	err = s.ler(ctx, func(r *sql.Rows) error {
		var id uint64
		var x Opcao
		var preco sql.NullFloat64
		if err := r.Scan(&id, &x.Onde, &preco, &x.Link, &x.Nota, &x.Escolhida); err != nil {
			return err
		}
		x.Preco = valor(preco)
		if i, ok := pos[id]; ok {
			out[i].Opcoes = append(out[i].Opcoes, x)
		}
		return nil
	}, `SELECT plano_id, onde, preco, link, nota, escolhida FROM rc_opcoes ORDER BY plano_id, ordem`)
	return out, err
}

// aberto trava o plano e diz se ele existe e ainda não foi comprado.
func aberto(ctx context.Context, tx *sql.Tx, id uint64) error {
	var comprado bool
	err := tx.QueryRowContext(ctx, `SELECT comprado_em IS NOT NULL FROM rc_planos WHERE id = ? FOR UPDATE`, id).Scan(&comprado)
	if err == sql.ErrNoRows {
		return httpx.NaoEncontrado("plano")
	}
	if err == nil && comprado {
		return httpx.Conflito("essa compra já foi feita")
	}
	return err
}

// id 0 = novo. Grava o plano inteiro: os passos e os lugares mandados ficam no lugar dos antigos.
func (s *Service) GravarPlano(ctx context.Context, id uint64, in Plano) (uint64, error) {
	if err := in.conferir(); err != nil {
		return 0, err
	}
	err := s.junto(ctx, func(tx *sql.Tx) error {
		if in.RecursoID > 0 {
			if err := existe(ctx, tx, in.RecursoID); err != nil {
				return err
			}
		}
		const campos = ` SET recurso_id = NULLIF(?, 0), modo = ?, nome = ?, melhora = ?, precisa = ?, nivel_alvo = ?, prazo = NULLIF(?, ''), limite = ?`
		v := []any{in.RecursoID, in.Modo, in.Nome, in.Melhora, in.Precisa, in.NivelAlvo, in.Prazo, in.Limite}
		if id == 0 {
			r, err := tx.ExecContext(ctx, `INSERT INTO rc_planos`+campos, v...)
			if err != nil {
				return err
			}
			n, err := r.LastInsertId()
			if err != nil {
				return err
			}
			id = uint64(n)
		} else {
			if err := aberto(ctx, tx, id); err != nil {
				return err
			}
			if _, err := tx.ExecContext(ctx, `UPDATE rc_planos`+campos+` WHERE id = ?`, append(v, id)...); err != nil {
				return err
			}
			for _, t := range []string{"rc_passos", "rc_opcoes"} {
				if _, err := tx.ExecContext(ctx, `DELETE FROM `+t+` WHERE plano_id = ?`, id); err != nil {
					return err
				}
			}
		}
		for i, x := range in.Passos {
			if _, err := tx.ExecContext(ctx, `INSERT INTO rc_passos (plano_id, ordem, texto, feito) VALUES (?, ?, ?, ?)`, id, i, x.Texto, x.Feito); err != nil {
				return err
			}
		}
		for i, x := range in.Opcoes {
			if _, err := tx.ExecContext(ctx, `INSERT INTO rc_opcoes (plano_id, ordem, onde, preco, link, nota, escolhida) VALUES (?, ?, ?, ?, ?, ?, ?)`, id, i, x.Onde, x.Preco, x.Link, x.Nota, x.Escolhida); err != nil {
				return err
			}
		}
		return nil
	})
	return id, err
}

// Comprar fecha o plano e põe o que você comprou no cadastro, tudo junto.
// Trocar: o novo entra com o nível alvo e o antigo fica parado (não é apagado).
// Completar: o novo entra sem nível, e quem sobe de nível é o recurso que ele completa.
func (s *Service) Comprar(ctx context.Context, id uint64, data string) (uint64, error) {
	if err := (Nivel{Data: data, Nivel: 1}).conferir(1); err != nil { // confere o dia
		return 0, err
	}
	var novo uint64
	err := s.junto(ctx, func(tx *sql.Tx) error {
		if err := aberto(ctx, tx, id); err != nil {
			return err
		}
		var recurso uint64
		var modo, nome string
		var alvo int
		if err := tx.QueryRowContext(ctx, `SELECT COALESCE(recurso_id, 0), modo, nome, nivel_alvo FROM rc_planos WHERE id = ?`, id).Scan(&recurso, &modo, &nome, &alvo); err != nil {
			return err
		}
		if nome == "" {
			return httpx.Invalido("antes, escreva no plano o que você comprou")
		}
		trocar := recurso > 0 && modo == "trocar"
		r, err := tx.ExecContext(ctx, `INSERT INTO rc_recursos (nome) VALUES (?)`, nome)
		if err != nil {
			if e, ok := erro(err).(*httpx.Erro); ok && e.Status == 409 {
				return httpx.Conflito("você já tem um recurso com esse nome. Mude o nome no plano, por exemplo pondo o modelo")
			}
			return err
		}
		n, err := r.LastInsertId()
		if err != nil {
			return err
		}
		novo = uint64(n)
		if recurso > 0 {
			if _, err := tx.ExecContext(ctx, `UPDATE rc_recursos n JOIN rc_recursos a ON a.id = ? SET n.tipo = a.tipo, n.serve = a.serve, n.uso = NULLIF(a.uso, 'parado') WHERE n.id = ?`, recurso, novo); err != nil {
				return err
			}
		}
		if trocar {
			if _, err := tx.ExecContext(ctx, `UPDATE rc_recursos SET uso = 'parado' WHERE id = ?`, recurso); err != nil {
				return err
			}
		}
		sobe := novo
		if recurso > 0 && !trocar {
			sobe = recurso
		}
		if err := marcar(ctx, tx, sobe, Nivel{Data: data, Nivel: alvo}); err != nil {
			return err
		}
		_, err = tx.ExecContext(ctx, `UPDATE rc_planos SET comprado_em = ? WHERE id = ?`, data, id)
		return err
	})
	return novo, err
}

func (s *Service) ExcluirPlano(ctx context.Context, id uint64) error {
	r, err := s.db.ExecContext(ctx, `DELETE FROM rc_planos WHERE id = ?`, id)
	if err != nil {
		return erro(err)
	}
	if n, _ := r.RowsAffected(); n == 0 {
		return httpx.NaoEncontrado("plano")
	}
	return nil
}
