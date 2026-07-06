package mux

import (
	"context"
	"net/http"
)

type contextKey int

const (
	varsKey contextKey = iota
	routeKey
)

// Vars returns the route variables for the current request, if any.
func Vars(r *http.Request) map[string]string {
	if rv := r.Context().Value(varsKey); rv != nil {
		return rv.(map[string]string)
	}
	return nil
}

// CurrentRoute returns the matched route for the current request, if any.
func CurrentRoute(r *http.Request) *Route {
	if rv := r.Context().Value(routeKey); rv != nil {
		return rv.(*Route)
	}
	return nil
}

func setVars(r *http.Request, val map[string]string) *http.Request {
	if oldVars := Vars(r); len(oldVars) > 0 {
		merged := make(map[string]string, len(oldVars)+len(val))
		for k, v := range oldVars {
			merged[k] = v
		}
		for k, v := range val {
			merged[k] = v
		}
		val = merged
	}
	return r.WithContext(context.WithValue(r.Context(), varsKey, val))
}

func setCurrentRoute(r *http.Request, val *Route) *http.Request {
	return r.WithContext(context.WithValue(r.Context(), routeKey, val))
}
