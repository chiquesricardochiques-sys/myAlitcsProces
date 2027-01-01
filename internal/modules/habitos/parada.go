package habitos

import (
	"context"
	"database/sql"
)

// O que o Meu dia usa para registrar um hábito dentro da transação dele.

// ParadaRegistrar anota que o hábito aconteceu. Nos de criar e de quebrar, um
// registro por dia já basta: se o dia já tem um, usa esse (criado = false).
func (s *Service) ParadaRegistrar(ctx context.Context, tx *sql.Tx, habito uint64, data string, hora *int) (reg uint64, criado bool, err error) {
	h, err := s.obter(ctx, habito)
	if err != nil {
		return 0, false, err
	}
	if h.Objetivo != "entender" {
		for _, r := range h.Registros {
			if r.Data == data && r.ID > 0 {
				if !r.Aconteceu {
					if _, err := tx.ExecContext(ctx, `UPDATE hb_registros SET aconteceu = 1, hora_min = ? WHERE id = ?`, hora, r.ID); err != nil {
						return 0, false, err
					}
				}
				return r.ID, false, avisarAgenda(ctx, tx, h, data)
			}
		}
	}
	res, err := tx.ExecContext(ctx, `INSERT INTO hb_registros SET habito_id = ?, data = ?, aconteceu = 1, hora_min = ?`, habito, data, hora)
	if err != nil {
		return 0, false, err
	}
	n, err := res.LastInsertId()
	if err != nil {
		return 0, false, err
	}
	return uint64(n), true, avisarAgenda(ctx, tx, h, data)
}

// ParadaMover leva o registro para outro dia ou hora.
func (s *Service) ParadaMover(ctx context.Context, tx *sql.Tx, habito, reg uint64, antes, data string, hora *int) error {
	h, err := s.obter(ctx, habito)
	if err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, `UPDATE hb_registros SET data = ?, hora_min = ? WHERE id = ?`, data, hora, reg); err != nil {
		return err
	}
	if antes != data {
		if err := avisarAgenda(ctx, tx, h, antes); err != nil {
			return err
		}
	}
	return avisarAgenda(ctx, tx, h, data)
}

// ParadaApagar tira o registro que a parada criou.
func (s *Service) ParadaApagar(ctx context.Context, tx *sql.Tx, habito, reg uint64, data string) error {
	h, err := s.obter(ctx, habito)
	if err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM hb_registros WHERE id = ?`, reg); err != nil {
		return err
	}
	return avisarAgenda(ctx, tx, h, data)
}
