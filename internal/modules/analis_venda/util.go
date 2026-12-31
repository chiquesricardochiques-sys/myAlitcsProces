package analisevenda

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"reflect"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/go-sql-driver/mysql"
)

var (
	ErrNaoEncontrado        = errors.New("registro não encontrado")
	ErrDadosInvalidos       = errors.New("dados inválidos")
	ErrJaExiste             = errors.New("já existe um registro desta etapa para esta análise")
	ErrAnaliseNaoEncontrada = errors.New("análise não encontrada")
	ErrProjetoNaoEncontrado = errors.New("projeto não encontrado")
)

func lerID(valor string) (uint64, error) {
	id, err := strconv.ParseUint(strings.TrimSpace(valor), 10, 64)
	if err != nil || id == 0 {
		return 0, ErrDadosInvalidos
	}
	return id, nil
}

func lerJSON(c *gin.Context, destino any) error {
	if err := json.NewDecoder(c.Request.Body).Decode(destino); err != nil {
		return ErrDadosInvalidos
	}
	return nil
}

func responderErro(c *gin.Context, err error) {
	switch {
	case errors.Is(err, ErrDadosInvalidos):
		c.JSON(http.StatusBadRequest, gin.H{"erro": err.Error()})

	case errors.Is(err, ErrNaoEncontrado),
		errors.Is(err, ErrAnaliseNaoEncontrada),
		errors.Is(err, ErrProjetoNaoEncontrado):
		c.JSON(http.StatusNotFound, gin.H{"erro": err.Error()})

	case errors.Is(err, ErrJaExiste):
		c.JSON(http.StatusConflict, gin.H{"erro": err.Error()})

	default:
		log.Printf("analisevenda: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{
			"erro": "erro interno ao executar operação",
		})
	}
}

// traduzir converte erros do MySQL em erros do módulo.
// 1062 = registro duplicado (etapa já existe); 1452 = análise não existe.
func traduzir(err error) error {
	var me *mysql.MySQLError
	if errors.As(err, &me) {
		switch me.Number {
		case 1062:
			return ErrJaExiste
		case 1452:
			return ErrAnaliseNaoEncontrada
		}
	}
	return err
}

// preenchidos devolve só as colunas cujo valor veio no JSON (ponteiro não nulo).
func preenchidos(colunas []string, valores []any) ([]string, []any) {
	cols := make([]string, 0, len(colunas))
	vals := make([]any, 0, len(valores))

	for i, v := range valores {
		rv := reflect.ValueOf(v)

		if rv.Kind() == reflect.Ptr {
			if rv.IsNil() {
				continue
			}
			v = rv.Elem().Interface()
		}

		cols = append(cols, colunas[i])
		vals = append(vals, v)
	}

	return cols, vals
}