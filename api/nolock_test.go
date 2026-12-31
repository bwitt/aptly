package api

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"

	ctx "github.com/aptly-dev/aptly/context"
	"github.com/aptly-dev/aptly/database/goleveldb"
	"github.com/aptly-dev/aptly/utils"
	"github.com/smira/flag"
	. "gopkg.in/check.v1"
)

type NoLockSuite struct{}

var _ = Suite(&NoLockSuite{})

func (s *NoLockSuite) TestVersionAndStorageWithoutDatabaseLock(c *C) {
	savedContext, savedDBRequests, savedConfig := context, dbRequests, utils.Config
	defer func() { context, dbRequests, utils.Config = savedContext, savedDBRequests, savedConfig }()

	dir := c.MkDir()
	configPath := filepath.Join(dir, "aptly.conf")
	config, err := json.Marshal(map[string]interface{}{
		"rootDir":       dir,
		"architectures": []string{},
	})
	c.Assert(err, IsNil)
	c.Assert(os.WriteFile(configPath, config, 0600), IsNil)

	flags := flag.NewFlagSet("no-lock-test", flag.ContinueOnError)
	flags.Bool("no-lock", true, "")
	flags.Int("db-open-attempts", 0, "")
	flags.String("config", configPath, "")
	flags.String("architectures", "", "")

	aptlyCtx, err := ctx.NewContext(flags)
	c.Assert(err, IsNil)
	defer aptlyCtx.Shutdown()

	router := Router(aptlyCtx)
	if dbRequests != nil {
		defer close(dbRequests)
	}

	// Hold the database lock as another process would.
	db, err := goleveldb.NewOpenDB(filepath.Join(dir, "db"))
	c.Assert(err, IsNil)
	defer func() { _ = db.Close() }()

	for _, path := range []string{"/api/version", "/api/storage"} {
		w := httptest.NewRecorder()
		req, err := http.NewRequest("GET", path, nil)
		c.Assert(err, IsNil)
		router.ServeHTTP(w, req)
		c.Check(w.Code, Equals, 200, Commentf("%s: %s", path, w.Body.String()))
	}

	// A database-backed endpoint still fails while the lock is held.
	w := httptest.NewRecorder()
	req, err := http.NewRequest("GET", "/api/repos", nil)
	c.Assert(err, IsNil)
	router.ServeHTTP(w, req)
	c.Check(w.Code, Equals, 500)
}
