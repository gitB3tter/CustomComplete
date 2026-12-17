package transport

import (
	"customcomplete/internal/meta"
	"errors"
	"fmt"
	"net/http"
	"slices"
	"strings"

	"github.com/gitB3tter/httpkit/routepath"

	"golang.org/x/text/language"
)

type route struct {
	methods       map[string]http.Handler
	corsPreflight http.Header
	corsActual    http.Header
}

// Mux wraps an http.ServeMux, registering a single path-only pattern per route
// and dispatching HTTP methods per path from an internal method table.
type Mux struct {
	mux    *http.ServeMux
	routes map[string]*route
}

// NewMux constructs an initialized Mux.
func NewMux() *Mux {
	return &Mux{
		mux:    http.NewServeMux(),
		routes: make(map[string]*route),
	}
}

// ServeHTTP dispatches incoming requests via the underlying ServeMux.
func (m *Mux) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Access-Control-Allow-Origin", "*")
	m.mux.ServeHTTP(w, r)
}

func isCORSPreflight(r *http.Request) bool {
	return r.Method == http.MethodOptions &&
		r.Header.Get("Origin") != "" &&
		r.Header.Get("Access-Control-Request-Method") != ""
}

func (m *Mux) handle(pattern, method string, h http.Handler) {
	m.handleWithCORS(pattern, method, h, nil, nil)
}

func (m *Mux) handleWithCORS(pattern, method string, h http.Handler, corsPreflight, corsActual http.Header) {
	rt, exists := m.routes[pattern]
	if !exists {
		rt = &route{
			methods:       make(map[string]http.Handler),
			corsPreflight: corsPreflight,
			corsActual:    corsActual,
		}
		m.routes[pattern] = rt
		m.mux.HandleFunc(pattern, func(w http.ResponseWriter, r *http.Request) {
			if isCORSPreflight(r) {
				SetHeaders(w.Header(), rt.corsPreflight)
				WriteNoBody(w, http.StatusNoContent)
				return
			}
			SetHeaders(w.Header(), rt.corsActual)
			if target, ok := rt.methods[r.Method]; ok {
				target.ServeHTTP(w, r)
				return
			}
			if r.Method == http.MethodHead {
				if target, ok := rt.methods[http.MethodGet]; ok {
					target.ServeHTTP(w, r)
					return
				}
			}
			w.Header().Set("Allow", strings.Join(allowedMethods(rt.methods), ", "))
			http.Error(w, http.StatusText(http.StatusMethodNotAllowed), http.StatusMethodNotAllowed)
		})
	}
	if _, dup := rt.methods[method]; dup {
		panic(fmt.Sprintf("transport.Mux: duplicate registration for %s %s", method, pattern))
	}
	rt.methods[method] = h
}

func (m *Mux) handleResource(mp *meta.Resource, method string, h http.Handler) {
	m.handleWithCORS(muxPattern(mp.Pattern()), method, h, mp.CORSHeaders(true), mp.CORSHeaders(false))
}

func allowedMethods(methods map[string]http.Handler) []string {
	out := make([]string, 0, len(methods)+1)
	for method := range methods {
		out = append(out, method)
	}
	if _, hasGet := methods[http.MethodGet]; hasGet {
		if _, hasHead := methods[http.MethodHead]; !hasHead {
			out = append(out, http.MethodHead)
		}
	}
	slices.Sort(out)
	return out
}

func (m *Mux) HandleOptions(mp *meta.Resource, fn http.HandlerFunc) {
	m.handleResource(mp, http.MethodOptions, NoBody(fn))
}

func (m *Mux) HandleGet(mp *meta.Resource, fn http.HandlerFunc) {
	m.handleResource(mp, http.MethodGet, NoBody(fn))
}

func (m *Mux) HandlePost(mp *meta.Resource, fn http.HandlerFunc) {
	if mp.Post == nil {
		panic("no POST meta for " + mp.Pattern().String())
	}
	m.handleResource(mp, http.MethodPost, LimitBody(fn, mp.Post.ContentTypes(), mp.Post.MaxContentSize))
}

func (m *Mux) HandlePatch(mp *meta.Resource, fn http.HandlerFunc) {
	if mp.Patch == nil {
		panic("no PATCH meta for " + mp.Pattern().String())
	}
	m.handleResource(mp, http.MethodPatch, LimitBody(fn, mp.Patch.ContentTypes, mp.Patch.MaxContentSize))
}

func (m *Mux) HandlePut(mp *meta.Resource, fn http.HandlerFunc) {
	if mp.Put == nil {
		panic("no PUT meta for " + mp.Pattern().String())
	}
	m.handleResource(mp, http.MethodPut, LimitBody(fn, mp.Get().ResponseTypes(), mp.Get().MaxContentSize()))
}

func (m *Mux) HandleDelete(mp *meta.Resource, fn http.HandlerFunc) {
	if mp.Delete == nil {
		panic("no DELETE meta for " + mp.Pattern().String())
	}
	m.handleResource(mp, http.MethodDelete, NoBody(fn))
}

func muxPattern(path routepath.Pattern) string {
	if path.String() == "/" {
		return "/{$}"
	}
	return path.String()
}

// Verify checks that every route in metaMap expands cleanly, matches its advertised
// HTTP methods on m without extra mutating handlers, and has GET handlers for
// all referenced Delete, Link, DocPath, SpecsPath, and schema $id targets.
func (m *Mux) Verify(metaMap meta.Meta) error {
	var errs []error
	mutating := []string{http.MethodPost, http.MethodPatch, http.MethodPut, http.MethodDelete}

	for _, pat := range metaMap.SortedPatterns() {
		mp := metaMap.MustResource(pat)
		expanded, err := expandDummy(mp.Pattern())
		if err != nil {
			errs = append(errs, fmt.Errorf("mux verify %s: expand failed: %w", mp.Pattern(), err))
			continue
		}

		methods := mp.Methods()
		wantBase := muxPattern(mp.Pattern())

		got, err := matchMuxPattern(m.mux, http.MethodGet, expanded)
		if err != nil {
			errs = append(errs, fmt.Errorf("mux verify %s: %w", mp.Pattern(), err))
		} else if got != wantBase {
			errs = append(errs, fmt.Errorf("mux verify %s: got pattern %q, want %q", mp.Pattern(), got, wantBase))
		} else {
			regMethods := m.routes[wantBase].methods
			for _, method := range methods {
				if method == http.MethodHead {
					if regMethods[http.MethodHead] == nil && regMethods[http.MethodGet] == nil {
						errs = append(errs, fmt.Errorf("mux verify %s %s: missing handler", method, mp.Pattern()))
					}
					continue
				}
				if regMethods[method] == nil {
					errs = append(errs, fmt.Errorf("mux verify %s %s: missing handler", method, mp.Pattern()))
				}
			}

			regKeys := make([]string, 0, len(regMethods))
			for k := range regMethods {
				regKeys = append(regKeys, k)
			}
			slices.Sort(regKeys)
			for _, regMethod := range regKeys {
				if !slices.Contains(methods, regMethod) {
					errs = append(errs, fmt.Errorf("mux verify %s %s: unadvertised handler registered (%q)", regMethod, mp.Pattern(), wantBase))
				}
			}

			for _, method := range mutating {
				if slices.Contains(methods, method) {
					continue
				}
				gotMut, err := matchMuxPattern(m.mux, method, expanded)
				if err != nil {
					errs = append(errs, fmt.Errorf("mux verify %s %s: %w", method, mp.Pattern(), err))
					continue
				}
				if gotMut != "" && gotMut != wantBase {
					errs = append(errs, fmt.Errorf("mux verify %s %s: unadvertised handler registered (%q)", method, mp.Pattern(), gotMut))
				}
			}
		}

		if mp.Delete != nil {
			if mp.Delete.Redirect != nil {
				if err := m.verifyGetRegistered(mp.Delete.Redirect); err != nil {
					errs = append(errs, fmt.Errorf("mux verify %s delete redirect: %w", mp.Pattern(), err))
				}
			}
			if mp.Delete.Fallback != nil {
				if err := m.verifyGetRegistered(mp.Delete.Fallback); err != nil {
					errs = append(errs, fmt.Errorf("mux verify %s delete fallback: %w", mp.Pattern(), err))
				}
			}
		}

		for _, link := range mp.Links() {
			if err := m.verifyGetRegistered(link.Pattern()); err != nil {
				errs = append(errs, fmt.Errorf("mux verify %s link %s: %w", mp.Pattern(), link.Pattern(), err))
			}
		}

		if err := m.verifyGetRegistered(mp.DocPath); err != nil {
			errs = append(errs, fmt.Errorf("mux verify %s doc: %w", mp.Pattern(), err))
		}

		for status, errResp := range mp.Get().Errors {
			if err := m.verifyGetRegistered(errResp.Schema); err != nil {
				errs = append(errs, fmt.Errorf("mux verify %s GET error %d schema: %w", mp.Pattern(), status, err))
			}
		}
	}

	if specsPath := metaMap.SpecsPath(); !specsPath.IsZero() {
		if err := m.verifyGetRegistered(specsPath); err != nil {
			errs = append(errs, fmt.Errorf("mux verify %s: %w", specsPath, err))
		}
	}

	checkedSchemas := make(map[routepath.Path]struct{})
	checkSchema := func(id routepath.Path) {
		if id.IsZero() {
			return
		}
		if _, seen := checkedSchemas[id]; seen {
			return
		}
		checkedSchemas[id] = struct{}{}
		if err := m.verifyGetRegistered(id); err != nil {
			errs = append(errs, fmt.Errorf("mux verify schema %s: %w", id, err))
		}
	}
	for _, rootFunc := range metaMap.Schemas() {
		checkSchema(rootFunc(language.English).ID)
	}
	for id := range ProblemSchemas() {
		checkSchema(id)
	}

	return errors.Join(errs...)
}

func expandDummy(pat routepath.Pattern) (routepath.Path, error) {
	params := pat.Params()
	if len(params) == 0 {
		return pat.Expand(nil)
	}
	dummy := make(map[routepath.Param]string, len(params))
	for _, p := range params {
		dummy[p] = "sample"
	}
	return pat.Expand(dummy)
}

func matchMuxPattern(mux *http.ServeMux, method string, path routepath.Path) (string, error) {
	req, err := http.NewRequest(method, "http://localhost"+path.String(), nil)
	if err != nil {
		return "", err
	}
	_, pattern := mux.Handler(req)
	return pattern, nil
}

func (m *Mux) verifyGetRegistered(pat routepath.Pattern) error {
	expanded, err := expandDummy(pat)
	if err != nil {
		return fmt.Errorf("expand %s: %w", pat, err)
	}
	got, err := matchMuxPattern(m.mux, http.MethodGet, expanded)
	if err != nil {
		return err
	}
	if got == "" {
		return fmt.Errorf("target %s has no GET handler on mux", pat)
	}
	if reg, ok := m.routes[got]; ok && reg.methods[http.MethodGet] == nil {
		return fmt.Errorf("target %s has no GET handler on mux", pat)
	}
	return nil
}
