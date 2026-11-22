package middleware

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/pro-assistance-dev/sprob/helper"
	"github.com/pro-assistance-dev/sprob/helpers/sql"
)

type Middleware struct {
	helper *helper.Helper
	ftsp   FTSPStore
}

func CreateMiddleware(helper *helper.Helper) *Middleware {
	return &Middleware{helper: helper, ftsp: newFTSPStore()}
}

func (m *Middleware) InjectFTSP() gin.HandlerFunc {
	return func(c *gin.Context) {
		if !strings.Contains(c.Request.URL.Path, "ftsp") {
			return
		}
		ftspQuery := &sql.FTSPQuery{}
		err := ftspQuery.FromForm(c)
		if m.helper.HTTP.HandleError(c, err) {
			// ⚠️ Без Abort запрос идёт дальше, хендлер пишет ВТОРОЕ тело
			// («Headers were already written»): клиент получает слейку 500-текста
			// и данных — невалидный ответ.
			c.Abort()
			return
		}

		ftsp, found := m.ftsp.GetOrCreateFTSP(ftspQuery)

		if !found {
			c.JSON(http.StatusOK, nil)
			c.Abort()
			return
		}

		m.helper.SQL.InjectFTSP2(c.Request, &ftsp)

		if err != nil {
			return
		}
		c.Next()
	}
}

func (m *Middleware) InjectRequestInfo() gin.HandlerFunc {
	return func(c *gin.Context) {
		m.InjectClaims()
		m.InjectFTSP()
		c.Next()
	}
}

func (m *Middleware) InjectClaims() gin.HandlerFunc {
	return func(c *gin.Context) {
		err := ClaimsSlice.Inject(c.Request, m.helper.Token)
		if m.helper.HTTP.HandleError(c, err) {
			return
		}
		if err != nil {
			return
		}
		c.Next()
	}
}

func (m *Middleware) methodIsAllowed(requestMethod string) bool {
	allowedMethods := []string{"POST", "OPTIONS", "GET", "PUT", "DELETE"}
	for _, allowedMethod := range allowedMethods {
		if requestMethod == allowedMethod {
			return true
		}
	}
	return false
}

func (m *Middleware) CORSMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		// CORS (правка 22.11.2026). Было: Allow-Origin="*" + Credentials="true".
		// Браузер ТАКОЕ ОТКЛОНЯЕТ: по спецификации `*` нельзя вместе с
		// credentials — запрос с `credentials: include` (ЛК/логин/keycloak) с
		// другого origin падал CORS-ошибкой, хотя сервер отвечал 200. Симптом
		// для человека — «бэк не отвечает» (на своём origin same-origin, поэтому
		// там не проявлялось).
		//
		// Правильно: если пришёл `Origin` — отражаем ЕГО (reflect) и оставляем
		// Credentials:true (так валидно); если Origin нет (curl, SSR, боты) —
		// отдаём `*` без credentials. `Vary: Origin` — чтобы прокси/кэш не
		// склеивали ответы разных origin'ов.
		origin := c.GetHeader("Origin")
		if origin != "" {
			c.Writer.Header().Set("Access-Control-Allow-Origin", origin)
			c.Writer.Header().Set("Access-Control-Allow-Credentials", "true")
			c.Writer.Header().Add("Vary", "Origin")
		} else {
			c.Writer.Header().Set("Access-Control-Allow-Origin", "*")
		}
		c.Writer.Header().Set("Access-Control-Allow-Headers", "Content-Type, Content-Length, Accept-Encoding, X-CSRF-Token, Authorization, accept, origin, Cache-Control, X-Requested-With")
		c.Writer.Header().Set("Access-Control-Allow-Methods", "POST, OPTIONS, GET, PUT, DELETE")
		c.Writer.Header().Set("Access-Control-Expose-Headers", "Content-Length, Content-Type")

		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(http.StatusNoContent)
			return
		}

		if !m.methodIsAllowed(c.Request.Method) {
			c.AbortWithStatus(http.StatusMethodNotAllowed)
			return
		}

		c.Next()
	}
}

func (m *Middleware) CheckPermission() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Next()
	}
}
