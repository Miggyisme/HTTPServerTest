package main

import (
	"context"
	"fmt"
	"net/http"

	"github.com/jackc/pgx/v5/pgxpool"
)

// func HelloWorldHandler(w http.ResponseWriter, r *http.Request) {
// 	fmt.Fprintf(w, "Hello World")
// }

func MakeHelloWorldHandler(pool *pgxpool.Pool) func(http.ResponseWriter, *http.Request) {
	return func(w http.ResponseWriter, r *http.Request) { // Aqui ta a lógica do endpoint
		ctx := context.Background()

		var count int
		row := pool.QueryRow(ctx, "select count(*) from users")
		err := row.Scan(&count)
		if err != nil {
			panic(err)
		}
		fmt.Fprintf(w, "Hello World . users count %d", count)
	}
}

func EscreveNoNavegador(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintf(w, "Hello World . users count")
}

func main() {
	ctx := context.Background()
	pool, err := pgxpool.New(ctx, "postgresql://postgres:abc@localhost:5434")
	if err != nil {
		panic(err)
	}
	// var mux2 *http.ServeMux
	mux := http.NewServeMux()
	mux.HandleFunc("/hello-world", MakeHelloWorldHandler(pool))
	mux.HandleFunc("/hello-world-2", EscreveNoNavegador)
	// mux.HandleFunc("/hello-world", HelloWorldHandler) // passa a funcao. É diferente de chamar a função
	fmt.Println("Iniciando servidor...")
	http.ListenAndServe(":9090", mux)
}
