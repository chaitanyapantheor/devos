package api

import "net/http"

type Server struct{ port string }

func NewServer(port string) *Server { return &Server{port: port} }

func (s *Server) Start() error {
	return http.ListenAndServe(":"+s.port, nil)
}
