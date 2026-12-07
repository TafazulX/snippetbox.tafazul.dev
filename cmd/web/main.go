package main

import (
	"os"
	"flag"
	"log/slog"
	"net/http"
)
type Application struct {
	logger *slog.Logger
}

func main() {
	addr:=flag.String("addr","localhost:4000","HTTP network adresss")
	flag.Parse()
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))
	    app := &Application{
    logger: logger,
}

	err:= http.ListenAndServe(*addr,app.routes())
	logger.Error(err.Error())
	os.Exit(1)
}