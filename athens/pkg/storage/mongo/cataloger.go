package mongo

import (
	"context"
	"regexp"

	"athens/pkg/errors"
	"athens/pkg/observ"
	"athens/pkg/paths"

	"github.com/sirupsen/logrus"

	"go.mongodb.org/mongo-driver/bson"
)

// CatalogResult holds paginated catalog data with total count.
type CatalogResult struct {
	Modules    []paths.AllPathParams
	TotalCount int
}

// CatalogWithPage returns paginated, sorted catalog entries using $skip/$limit.
// page is 1-based. Returns modules and totalCount.
func (s *ModuleStore) CatalogWithPage(ctx context.Context, page, pageSize int, moduleFilter, versionFilter string) (CatalogResult, error) {
	var op errors.Op = "mongo.CatalogWithPage"
	ctx, span := observ.StartSpan(ctx, op.String())
	defer span.End()

	if page < 1 {
		page = 1
	}
	logrus.WithFields(logrus.Fields{
		"page":     page,
		"pageSize": pageSize,
		"skip":     (page - 1) * pageSize,
	}).Debug("CatalogWithPage called")

	c := s.client.Database(s.db).Collection(s.coll)

	// Build the common pipeline stages
	buildPipeline := func(withSkipAndLimit bool) []bson.M {
		pipeline := []bson.M{}

		if moduleFilter != "" {
			pipeline = append(pipeline, bson.M{
				"$match": bson.M{"module": bson.M{"$regex": regexp.QuoteMeta(moduleFilter)}},
			})
		}

		pipeline = append(pipeline, bson.M{
			"$group": bson.M{
				"_id":      "$module",
				"versions": bson.M{"$addToSet": "$version"},
			},
		})

		if versionFilter != "" {
			pipeline = append(pipeline, bson.M{
				"$match": bson.M{
					"versions": bson.M{"$elemMatch": bson.M{"$regex": regexp.QuoteMeta(versionFilter)}},
				},
			})
		}

		pipeline = append(pipeline, bson.M{"$sort": bson.M{"_id": 1}})

		if withSkipAndLimit {
			skip := int64((page - 1) * pageSize)
			pipeline = append(pipeline, bson.M{
				"$skip": skip,
			})
			pipeline = append(pipeline, bson.M{"$limit": int64(pageSize)})
		}

		return pipeline
	}

	// Run both paginated and count queries in parallel
	type ctxPair struct {
		res []paths.AllPathParams
		err error
	}
	type countPair struct {
		count int
		err   error
	}

	modulesCh := make(chan ctxPair, 1)
	countCh := make(chan countPair, 1)

	go func() {
		pipeline := buildPipeline(true)

		tctx, cancel := context.WithTimeout(ctx, s.timeout)
		defer cancel()

		cursor, err := c.Aggregate(tctx, pipeline)
		if err != nil {
			select {
			case modulesCh <- ctxPair{nil, err}:
			case <-ctx.Done():
			}
			return
		}
		defer cursor.Close(ctx)

		type result struct {
			Module   string   `bson:"_id"`
			Versions []string `bson:"versions"`
		}

		var results []result
		if err := cursor.All(ctx, &results); err != nil {
			select {
			case modulesCh <- ctxPair{nil, err}:
			case <-ctx.Done():
			}
			return
		}

		out := make([]paths.AllPathParams, 0, len(results))
		for _, r := range results {
			out = append(out, paths.AllPathParams{
				Module:  r.Module,
				Version: r.Versions[0],
			})
		}
		var firstModule string
		if len(results) > 0 {
			firstModule = results[0].Module
		}
		logrus.WithFields(logrus.Fields{
			"page":        page,
			"pageSize":    pageSize,
			"resultCount": len(results),
			"firstModule": firstModule,
		}).Debug("CatalogWithPage results")
		select {
		case modulesCh <- ctxPair{out, nil}:
		case <-ctx.Done():
		}
	}()

	go func() {
		// Count pipeline uses $facet to get count from grouped results
		countPipeline := buildPipeline(false)
		countPipeline = append(countPipeline, bson.M{
			"$count": "total",
		})

		tctx, cancel := context.WithTimeout(ctx, s.timeout)
		defer cancel()

		cursor, err := c.Aggregate(tctx, countPipeline)
		if err != nil {
			select {
			case countCh <- countPair{0, err}:
			case <-ctx.Done():
			}
			return
		}
		defer cursor.Close(ctx)

		var countResults []struct {
			Total int `bson:"total"`
		}
		if err := cursor.All(ctx, &countResults); err != nil {
			select {
			case countCh <- countPair{0, err}:
			case <-ctx.Done():
			}
			return
		}

		totalCount := 0
		if len(countResults) > 0 {
			totalCount = countResults[0].Total
		}
		select {
		case countCh <- countPair{totalCount, nil}:
		case <-ctx.Done():
		}
	}()

	modPair := <-modulesCh
	if modPair.err != nil {
		return CatalogResult{}, errors.E(op, modPair.err)
	}

	cntPair := <-countCh
	if cntPair.err != nil {
		return CatalogResult{}, errors.E(op, cntPair.err)
	}

	return CatalogResult{
		Modules:    modPair.res,
		TotalCount: cntPair.count,
	}, nil
}
