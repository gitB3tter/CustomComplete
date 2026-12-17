package main

import (
	"context"
	"customcomplete/internal/admin"
	"customcomplete/internal/cache"
	"customcomplete/internal/catalog"
	"customcomplete/internal/docs"
	"customcomplete/internal/home"
	"customcomplete/internal/meta"
	"customcomplete/internal/progress"
	"customcomplete/internal/routes"
	"customcomplete/internal/store"
	"customcomplete/internal/suggestions"
	"customcomplete/internal/textprocessing"
	"customcomplete/internal/texts"
	"customcomplete/internal/transport"
	"customcomplete/internal/ui"
	"customcomplete/internal/weblinking"
	"customcomplete/static"
	_ "embed"
	"flag"
	"log"
	"net"
	"net/http"
	"net/url"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"
)

//go:embed favicon-light.ico
var faviconLight []byte

//go:embed favicon-dark.ico
var faviconDark []byte

//go:embed robots.txt
var robotsTxt []byte

func main() {

	var err error
	var readWrite store.ReadWrite
	var read store.Read

	reset := flag.Bool("reset", false, "if the db should be reset on server start")
	addr := flag.String("addr", ":8080", "listen address")
	dbPath := flag.String("db", "customcomplete.db", "SQLite database file (created if missing)")
	numWorkers := flag.Int("workers", 2, "Number of Async background workers")

	flag.Parse()

	if *reset {
		err = store.ResetDB(*dbPath)
		if err != nil {
			log.Fatal(err)
		}
	}

	host, port, err := net.SplitHostPort(*addr)
	if err != nil {
		log.Fatalf("invalid address: %v", err)
	}
	if host == "" || host == "0.0.0.0" || host == "::" {
		host = "localhost"
	}
	origin := &url.URL{Scheme: "http", Host: net.JoinHostPort(host, port)}

	weblinking.Init(origin)

	if readWrite, err = store.GetReadWrite(*dbPath); err != nil {
		log.Fatal(err)
	}
	if err = readWrite.Ping(); err != nil {
		log.Fatal(err)
	}
	if read, err = store.GetRead(*dbPath); err != nil {
		log.Fatal(err)
	}
	if err = read.Ping(); err != nil {
		log.Fatal(err)
	}

	// async job workers, worker channel
	broker := progress.NewBroker()
	jobs := make(chan int64, 100)
	var wg sync.WaitGroup
	if err = textprocessing.Init(readWrite); err != nil {
		log.Fatal(err)
	}
	ctxWorker, cancelWorkers := context.WithCancel(context.Background())
	defer cancelWorkers()
	for workerID := 1; workerID <= *numWorkers; workerID++ {
		wg.Add(1)
		go textprocessing.Worker(ctxWorker, workerID, readWrite, read, broker, jobs, &wg)
	}

	rootMux := http.NewServeMux()

	//admin endpoints (only reachable from localhost)
	adminMux := admin.NewMux()
	rootMux.Handle("/admin/", adminMux)

	mainMux := transport.NewMux()
	rootMux.Handle("/", transport.Log(transport.Recover(transport.NegotiateLanguage(mainMux))))

	var baseTemplates *ui.BaseTemplates
	baseTemplates, err = ui.NewBaseTemplates()
	if err != nil {
		log.Fatal(err)
	}

	metaHome, err := home.Meta()
	if err != nil {
		log.Fatal(err)
	}
	metaTexts, err := texts.Meta()
	if err != nil {
		log.Fatal(err)
	}
	metaSuggestions, err := suggestions.Meta()
	if err != nil {
		log.Fatal(err)
	}
	meta, err := meta.MergeMeta(
		meta.Config{RootPath: routes.RootPath, SpecsPath: routes.DocsSpecsPath},
		metaHome,
		metaTexts,
		metaSuggestions,
	)
	if err != nil {
		log.Fatal(err)
	}

	//home
	// /
	homeHandler, err := home.NewHandler(baseTemplates.MustFork(), meta)
	if err != nil {
		log.Fatal(err)
	}
	homeHandler.Register(mainMux)

	// http resources
	// /texts and below
	textservice := catalog.NewService(readWrite, read, broker, jobs)
	textsHandler, err := texts.NewHandler(textservice, baseTemplates.MustFork(), meta)
	if err != nil {
		log.Fatal(err)
	}
	textsHandler.Register(mainMux)

	//suggestions
	// /suggestions
	suggestHandler, err := suggestions.NewHandler(read, baseTemplates.MustFork(), meta)
	if err != nil {
		log.Fatal(err)
	}
	suggestHandler.Register(mainMux)

	// docs (link-rel definitions, json profiles, ...)
	// /docs and below
	docsHandler, err := docs.NewHandler(baseTemplates.MustFork(), meta)
	if err != nil {
		log.Fatal(err)
	}
	docsHandler.Register(mainMux)

	if err := mainMux.Verify(meta); err != nil {
		log.Fatal(err)
	}

	// static assets
	rootMux.Handle("/static/", withCacheControlAssets(http.StripPrefix("/static/", http.FileServer(http.FS(static.FS)))))

	rootMux.HandleFunc("GET /favicon-light.ico", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "image/x-icon")
		w.Header().Set("Cache-Control", cache.Public(time.Hour, time.Hour*24).String())
		w.Write(faviconLight)
	})

	rootMux.HandleFunc("GET /favicon-dark.ico", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "image/x-icon")
		w.Header().Set("Cache-Control", cache.Public(time.Hour, time.Hour*24).String())
		w.Write(faviconDark)
	})

	// Fallback / standard route
	rootMux.HandleFunc("GET /favicon.ico", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "image/x-icon")
		w.Header().Set("Cache-Control", cache.Public(time.Hour, time.Hour*24).String())
		w.Write(faviconLight)
	})

	rootMux.HandleFunc("GET /robots.txt", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/plain")
		w.Header().Set("Cache-Control", cache.Public(time.Hour, time.Hour*24).String())
		w.Write(robotsTxt)
	})

	server := &http.Server{
		Addr:         *addr,
		Handler:      rootMux,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 30 * time.Second,
	}

	go func() {
		log.Printf("Server listening on %s", server.Addr)
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Listen failed: %v", err)
		}
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM)

	<-stop
	log.Println("Shutdown signal received. Trapping state...")

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	_ = server.Shutdown(ctx)

	close(jobs)

	cancelWorkers()

	wg.Wait()

	read.Close()
	readWrite.Close()

	log.Println("Clean shutdown complete. System exits safely.")

}

func withCacheControlAssets(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// cache for 1 day (86400s), stale-while-revalidate for 1 week (604800s)
		w.Header().Set("Cache-Control", cache.Public(86400, 604800).String())

		next.ServeHTTP(w, r)
	})
}
