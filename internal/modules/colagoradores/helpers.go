package colaboradores

import (
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/go-sql-driver/mysql"
)

const (
	layoutData     = "2006-01-02"
	layoutDataHora = "2006-01-02 15:04:05"
)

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

func obrigatorioAte(valor string, max int, rotulo string) (string, error) {
	valor = strings.TrimSpace(valor)

	if valor == "" {
		return "", erroInvalido("informe " + rotulo)
	}

	if utf8.RuneCountInString(valor) > max {
		return "", erroInvalido(fmt.Sprintf("%s deve ter no máximo %d caracteres", rotulo, max))
	}

	return valor, nil
}

func opcionalAte(p *string, max int, rotulo string) (*string, error) {
	p = limparTexto(p)

	if p != nil && utf8.RuneCountInString(*p) > max {
		return nil, erroInvalido(fmt.Sprintf("%s deve ter no máximo %d caracteres", rotulo, max))
	}

	return p, nil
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

// normalizarDataHora aceita "AAAA-MM-DD", com hora (HH:MM ou HH:MM:SS),
// separada por espaço ou T, e devolve sempre "AAAA-MM-DD HH:MM:SS".
func normalizarDataHora(p *string, campo string) (*string, error) {
	p = limparTexto(p)
	if p == nil {
		return nil, nil
	}

	formatos := []string{
		layoutDataHora,
		"2006-01-02T15:04:05",
		"2006-01-02 15:04",
		"2006-01-02T15:04",
		layoutData,
	}

	for _, formato := range formatos {
		if t, err := time.Parse(formato, *p); err == nil {
			valor := t.Format(layoutDataHora)
			return &valor, nil
		}
	}

	return nil, erroInvalido("data/hora inválida em " + campo + ": use AAAA-MM-DD HH:MM")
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

// resolverStatus devolve o padrão quando vazio e valida contra a lista.
func resolverStatus(p *string, padrao string, validos []string) (string, error) {
	if p == nil || strings.TrimSpace(*p) == "" {
		return padrao, nil
	}

	valor := minusculo(*p)
	if !contem(validos, valor) {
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