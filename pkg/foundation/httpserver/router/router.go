package router

import (
	"github.com/go-chi/chi/v5"

	"slogger/pkg/foundation/httpserver"
)

// Module is implemented by each business module's infra/http adapter.
type Module interface {
	Mount(r chi.Router)
}

func MountModules(r chi.Router, modules ...Module) {
	for _, module := range modules {
		if module == nil {
			continue
		}

		module.Mount(r)
	}
}

type Router struct {
	chi     chi.Router
	mappers []httpserver.ErrorMapper
}

func New(r chi.Router, mappers ...httpserver.ErrorMapper) *Router {
	return &Router{
		chi:     r,
		mappers: mappers,
	}
}

func Route(r chi.Router, pattern string, mapper httpserver.ErrorMapper, fn func(r *Router)) {
	var mappers []httpserver.ErrorMapper
	if mapper != nil {
		mappers = []httpserver.ErrorMapper{mapper}
	}

	r.Route(pattern, func(sub chi.Router) {
		fn(New(sub, mappers...))
	})
}

func (rt *Router) Get(pattern string, fn httpserver.HandlerFunc) {
	rt.chi.Get(pattern, httpserver.Handle(fn, rt.mappers...))
}

func (rt *Router) Post(pattern string, fn httpserver.HandlerFunc) {
	rt.chi.Post(pattern, httpserver.Handle(fn, rt.mappers...))
}

func (rt *Router) Put(pattern string, fn httpserver.HandlerFunc) {
	rt.chi.Put(pattern, httpserver.Handle(fn, rt.mappers...))
}

func (rt *Router) Patch(pattern string, fn httpserver.HandlerFunc) {
	rt.chi.Patch(pattern, httpserver.Handle(fn, rt.mappers...))
}

func (rt *Router) Delete(pattern string, fn httpserver.HandlerFunc) {
	rt.chi.Delete(pattern, httpserver.Handle(fn, rt.mappers...))
}
