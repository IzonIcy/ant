package tests

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/skudra-go/ant"
	"github.com/skudra-go/ant/internal/testdb"
)

type GfiArticle struct {
	ID    int64
	Title string
}

func (GfiArticle) Configure(b *ant.ModelBuilder[GfiArticle]) { b.Table("gfi_articles") }

var GfiArticles = ant.Fields[GfiArticle]()

type GfiArticleDB struct {
	ant.Context
	Articles ant.Table[GfiArticle]
}

func TestGfiPageNumberPastTheEnd(t *testing.T) {
	testdb.ForEach(t, func(t *testing.T, target testdb.Target) {
		ctx := context.Background()

		_, err := target.DB.ExecContext(ctx, `CREATE TABLE gfi_articles (id BIGINT PRIMARY KEY, title VARCHAR(100) NOT NULL)`)
		require.NoError(t, err)
		t.Cleanup(func() { _, _ = target.DB.ExecContext(context.Background(), `DROP TABLE gfi_articles`) })

		db, err := ant.Open[GfiArticleDB](ctx, target.Dialect, target.DSN)
		require.NoError(t, err)
		t.Cleanup(func() { _ = db.Close() })

		require.NoError(t, db.Articles.Insert(ctx, &GfiArticle{ID: 1, Title: "first"}))
		require.NoError(t, db.Articles.Insert(ctx, &GfiArticle{ID: 2, Title: "second"}))

		// A page number from ?page=..., far past the last page.
		for _, c := range []struct{ number, size int }{
			{1<<62 + 1, 4}, // (number-1)*size wraps to 0
			{1<<62 + 1, 2}, // wraps to a negative offset
		} {
			page, err := db.Articles.Query().OrderBy(&GfiArticles.ID).Page(ctx, c.number, c.size)
			if err != nil {
				require.ErrorIs(t, err, ant.ErrPaging, "page %d size %d", c.number, c.size)

				continue
			}

			require.Empty(t, page.Items, "page %d size %d returned rows of another page", c.number, c.size)
		}
	})
}
