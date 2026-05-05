package actions

import (
	"athens/pkg/errors"
	"athens/pkg/log"
	"athens/pkg/observ"
	"athens/pkg/storage"
	"athens/pkg/storage/mongo"
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
)

const defaultPageSize = 1000

// ModuleInfo 表示一个模块及其所有版本
type ModuleInfo struct {
	Module   string   `json:"module"`   // 模块路径
	Versions []string `json:"versions"` // 该模块的所有版本
}

type catalogRes struct {
	Modules    []ModuleInfo `json:"modules"`
	TotalCount int          `json:"totalCount,omitempty"`
}

func catalogHandler(s storage.Backend) http.HandlerFunc {
	const op errors.Op = "actions.CatalogHandler"
	ms, isModuleStore := s.(*mongo.ModuleStore)
	f := func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		if !isModuleStore {
			w.WriteHeader(http.StatusNotImplemented)
			return
		}

		lggr := log.EntryFromContext(r.Context())

		pageSize, err := getLimitFromParam(r.FormValue("pagesize"))
		if err != nil {
			lggr.SystemErr(err)
			w.WriteHeader(http.StatusInternalServerError)
			return
		}

		moduleFilter := strings.TrimSpace(r.FormValue("module"))
		versionFilter := strings.TrimSpace(r.FormValue("version"))

		pageStr := r.FormValue("page")
		if pageStr == "" {
			pageStr = "1"
		}
		page, err := strconv.Atoi(pageStr)
		if err != nil || page < 1 {
			lggr.SystemErr(errors.E(op, "invalid page"))
			w.WriteHeader(http.StatusBadRequest)
			return
		}

		catalogHandlerWithPage(w, r, lggr, ms, page, pageSize, moduleFilter, versionFilter)
	}
	return http.HandlerFunc(f)
}

	// catalogHandlerWithPage 使用 $skip/$limit 支持任意页跳转。
func catalogHandlerWithPage(w http.ResponseWriter, r *http.Request, lggr log.Entry, ms *mongo.ModuleStore, page, pageSize int, moduleFilter, versionFilter string) {
	const op errors.Op = "actions.CatalogWithPage"
	lggr.Debugf("catalogHandlerWithPage: page=%d, pageSize=%d", page, pageSize)

	ctx, span := observ.StartSpan(r.Context(), op.String())
	defer span.End()

	result, err := ms.CatalogWithPage(ctx, page, pageSize, moduleFilter, versionFilter)
	if err != nil {
		lggr.SystemErr(err)
		w.WriteHeader(errors.Kind(err))
		return
	}

	modules := make([]ModuleInfo, 0, len(result.Modules))
	for _, mod := range result.Modules {
		modules = append(modules, ModuleInfo{
			Module:   mod.Module,
			Versions: []string{mod.Version},
		})
	}

	res := catalogRes{
		Modules:    modules,
		TotalCount: result.TotalCount,
	}
	if err = json.NewEncoder(w).Encode(res); err != nil {
		lggr.SystemErr(errors.E(op, err))
	}
}

// getLimitFromParam converts a URL query parameter into an int
// otherwise converts defaultPageSize constant.
func getLimitFromParam(param string) (int, error) {
	if param == "" {
		return defaultPageSize, nil
	}
	return strconv.Atoi(param)
}
