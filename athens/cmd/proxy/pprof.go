//go:build !no_pprof
// +build !no_pprof

package main

import (
	"net/http"
	"net/http/pprof"
)

func pprofIndex(w http.ResponseWriter, r *http.Request) {
	pprof.Index(w, r)
}

func pprofCmdline(w http.ResponseWriter, r *http.Request) {
	pprof.Cmdline(w, r)
}

func pprofProfile(w http.ResponseWriter, r *http.Request) {
	pprof.Profile(w, r)
}

func pprofSymbol(w http.ResponseWriter, r *http.Request) {
	pprof.Symbol(w, r)
}

func pprofTrace(w http.ResponseWriter, r *http.Request) {
	pprof.Trace(w, r)
}

func pprofDefault(w http.ResponseWriter, r *http.Request) {
	http.DefaultServeMux.ServeHTTP(w, r)
}
