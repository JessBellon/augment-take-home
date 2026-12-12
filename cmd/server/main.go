package main

import (
	"log"
	"net/http"

	"connectrpc.com/connect/v2"
	"connectrpc.com/connect/v2/connecthttp"
	// "github.com/JessBellon/augment-funds".
	"github.com/JessBellon/augment-funds/gen/fund/v1/fundv1connect"
)

func main() {
	// 1. Create the Connect server and pass any server-wide interceptors.
	server := connect.NewServer(
	// validate.NewServerInterceptor(),
	)

	// 2. Register your service implementation onto the Connect server.
	// service := augment.Service{
	// 	FS: augment.NewFundStore(),
	// 	TS: augment.NewTransferStore(),
	// }
	fundv1connect.RegisterFundServiceHandler(server, nil)

	// 3. Mount the Connect server onto a standard http.ServeMux.
	mux := http.NewServeMux()
	connecthttp.Mount(mux, server)

	// You can also register standard HTTP routes alongside your RPC procedures.
	mux.HandleFunc("/healthz", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	})

	// 4. Configure protocols to support HTTP/1.1 and unencrypted HTTP/2 (h2c) for gRPC.
	protocols := new(http.Protocols)
	protocols.SetHTTP1(true)
	protocols.SetUnencryptedHTTP2(true)

	httpServer := &http.Server{
		Addr:      "localhost:8080",
		Handler:   mux,
		Protocols: protocols,
	}

	log.Println("Server listening on http://localhost:8080")
	if err := httpServer.ListenAndServe(); err != nil {
		log.Fatal(err)
	}
}
