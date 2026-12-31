package httpx

import (
	"errors"
	"log"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

// Erro com status HTTP. Os serviços devolvem estes; o controller só chama Responder.
type Erro struct {
	Status    int
	Msg       string
	Conflitos any // preenchido quando o erro é um choque de horário
}

func (e *Erro) Error() string { return e.Msg }

func Invalido(msg string) error { return &Erro{Status: http.StatusBadRequest, Msg: msg} }
func NaoEncontrado(oque string) error {
	return &Erro{Status: http.StatusNotFound, Msg: oque + " não encontrado"}
}
func Conflito(msg string) error { return &Erro{Status: http.StatusConflict, Msg: msg} }

func Responder(c *gin.Context, err error) {
	var e *Erro
	if errors.As(err, &e) {
		if e.Conflitos != nil {
			c.JSON(e.Status, gin.H{"erro": e.Msg, "conflitos": e.Conflitos})
			return
		}
		c.JSON(e.Status, gin.H{"erro": e.Msg})
		return
	}

	log.Printf("erro interno em %s %s: %v", c.Request.Method, c.Request.URL.Path, err)
	c.JSON(http.StatusInternalServerError, gin.H{"erro": "erro interno"})
}

// Lê um parâmetro numérico da rota. Já responde 400 se for inválido.
func ID(c *gin.Context, param string) (uint64, bool) {
	id, err := strconv.ParseUint(c.Param(param), 10, 64)
	if err != nil || id == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"erro": param + " inválido"})
		return 0, false
	}

	return id, true
}

// Lê o corpo JSON. Já responde 400 se for inválido.
func Corpo(c *gin.Context, destino any) bool {
	if err := c.ShouldBindJSON(destino); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"erro": "corpo da requisição inválido"})
		return false
	}

	return true
}

// CORS com cache de pré-verificação: o navegador guarda a resposta do
// OPTIONS por 24h em vez de repetir antes de toda chamada.
func CORS() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Header("Access-Control-Allow-Origin", "*")
		c.Header("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		c.Header("Access-Control-Allow-Headers", "Content-Type, Authorization")
		c.Header("Access-Control-Max-Age", "86400")

		if c.Request.Method == http.MethodOptions {
			c.AbortWithStatus(http.StatusNoContent)
			return
		}

		c.Next()
	}
}
