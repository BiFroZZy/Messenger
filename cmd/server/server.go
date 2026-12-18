package server
import (
	"html/template"
	"io"

	"Messanger/internal/configs"
	"Messanger/internal/logger"
	"Messanger/internal/websocket"
	m "Messanger/internal/transport/http"

	"github.com/labstack/echo/v4"
	"github.com/rs/zerolog"
)
type Server struct{
	e *echo.Echo
	cfg *configs.Config
	logger zerolog.Logger
}

type Template struct{
	templates *template.Template
}

func (t *Template) Render(w io.Writer, name string, data interface{}, c echo.Context) error{
	return t.templates.ExecuteTemplate(w, name, data)  
}

func New(cfg *configs.Config) *Server{
	e := echo.New()
	logger := logger.Logger()
	return &Server{
		e: e,
		cfg: cfg,
		logger: logger,
	}
}
func (s *Server) SetTempaltes(){
	s.e.Static("/web/static", "web/static") 
	templates, err := template.ParseGlob("web/templates/*.html"); 
	if err != nil {
		s.logger.Err(err).Msg("Error with templates")
	}
	s.e.Renderer = &Template{templates: templates} 
}

func (s *Server) Start() error{
	m.StartMiddlewares(s.e)
	s.SetTempaltes()
	
	go websocket.HandleMessages()
	if err := s.e.Start(s.cfg.ServerPort); err !=nil{
		return err
	}
	return nil
}