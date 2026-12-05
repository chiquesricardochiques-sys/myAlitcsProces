package recursos

import (
	"database/sql"
	"errors"
	"strings"
	"time"

	"github.com/go-sql-driver/mysql"
)

const layoutData = "2006-01-02"

// scanner é satisfeito por *sql.Row e *sql.Rows.
type scanner interface {
	Scan(dest ...any) error
}

func contem(lista []string, valor string) bool {
	for _, item := range lista {
		if item == valor {
			return true
		}
	}
	return false
}

func minusculo(valor string) string {
	return strings.ToLower(strings.TrimSpace(valor))
}

// ---------- conversões de NULL ----------

func textoPtr(v sql.NullString) *string {
	if !v.Valid {
		return nil
	}
	valor := v.String
	return &valor
}

func floatPtr(v sql.NullFloat64) *float64 {
	if !v.Valid {
		return nil
	}
	valor := v.Float64
	return &valor
}

func intPtr(v sql.NullInt64) *int64 {
	if !v.Valid {
		return nil
	}
	valor := v.Int64
	return &valor
}

// ---------- normalização e validação ----------

// limparTexto remove espaços e transforma vazio em nil.
func limparTexto(p *string) *string {
	if p == nil {
		return nil
	}

	valor := strings.TrimSpace(*p)
	if valor == "" {
		return nil
	}

	return &valor
}

// normalizarData valida AAAA-MM-DD. Vazio vira nil.
func normalizarData(p *string, campo string) (*string, error) {
	p = limparTexto(p)
	if p == nil {
		return nil, nil
	}

	if _, err := time.Parse(layoutData, *p); err != nil {
		return nil, erroInvalido("data inválida em " + campo + ": use AAAA-MM-DD")
	}

	return p, nil
}

// validarOrdemDatas garante fim >= início (formato ISO compara como texto).
func validarOrdemDatas(inicio, fim *string, campoInicio, campoFim string) error {
	if inicio == nil || fim == nil {
		return nil
	}

	if *fim < *inicio {
		return erroInvalido(campoFim + " não pode ser anterior a " + campoInicio)
	}

	return nil
}

func validarValorNaoNegativo(valor *float64, campo string) error {
	if valor != nil && *valor < 0 {
		return erroInvalido(campo + " não pode ser negativo")
	}
	return nil
}

// resolverStatus devolve o padrão quando vazio e valida ativo/inativo.
func resolverStatus(p *string, padrao string) (string, error) {
	if p == nil || strings.TrimSpace(*p) == "" {
		return padrao, nil
	}

	valor := minusculo(*p)
	if !contem([]string{"ativo", "inativo"}, valor) {
		return "", erroInvalido("status inválido")
	}

	return valor, nil
}

// ---------- erros de banco ----------

func numeroMySQL(err error) uint16 {
	var mysqlErr *mysql.MySQLError
	if errors.As(err, &mysqlErr) {
		return mysqlErr.Number
	}
	return 0
}

// traduzirErroBanco converte erros comuns do MySQL em erros de negócio.
func traduzirErroBanco(err error) *Erro {
	switch numeroMySQL(err) {
	case 1062:
		return erroConflito("registro duplicado")
	case 1451:
		return ErrPossuiDependencias
	case 1452:
		return ErrReferenciaInvalida
	case 3819, 4025:
		return erroInvalido("os valores informados violam uma regra do banco")
	}
	return nil
}

func semLinhas(err error, naoEncontrado *Erro) error {
	if errors.Is(err, sql.ErrNoRows) {
		return naoEncontrado
	}
	return err
}