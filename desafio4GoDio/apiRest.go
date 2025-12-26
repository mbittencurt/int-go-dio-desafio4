package main

import (
	"encoding/json"
	"io"
	"log"
	"net/http"
	"os"
	"strconv"
	
	"github.com/gorilla/mux"
)


type Pedido struct {
	ID             int    `json:"id"`
	Nome           string `json:"nome"`
	CEP            string `json:"cep"`
	Produto        string `json:"produto"`
	Quantidade     int    `json:"quantidade"`
	FormaPagamento string `json:"forma_pagamento"`
}

var pedidos []Pedido
var proximoID = 1


func carregarPedidos() []Pedido {
	file, err := os.Open("pedidos.json")
	if err != nil {
		log.Fatal("Erro ao abrir pedidos.json:", err)
	}
	defer file.Close()

	bytes, err := io.ReadAll(file)
	if err != nil {
		log.Fatal("Erro ao ler arquivo JSON:", err)
	}

	var pedidosCarregados []Pedido
	err = json.Unmarshal(bytes, &pedidosCarregados)
	if err != nil {
		log.Fatal("Erro ao converter JSON:", err)
	}

	return pedidosCarregados
}

func listarPedidos(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(pedidos)
}

func buscarPedido(w http.ResponseWriter, r *http.Request) {
	params := mux.Vars(r)
	id, err := strconv.Atoi(params["id"])
	if err != nil {
		http.Error(w, "ID inválido", http.StatusBadRequest)
		return
	}

	for _, pedido := range pedidos {
		if pedido.ID == id {
			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(pedido)
			return
		}
	}

	http.NotFound(w, r)
}

func criarPedido(w http.ResponseWriter, r *http.Request) {
	var novoPedido Pedido

	err := json.NewDecoder(r.Body).Decode(&novoPedido)
	if err != nil {
		http.Error(w, "JSON inválido", http.StatusBadRequest)
		return
	}

	novoPedido.ID = proximoID
	proximoID++

	pedidos = append(pedidos, novoPedido)

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(novoPedido)
}

func atualizarPedido(w http.ResponseWriter, r *http.Request) {
	params := mux.Vars(r)
	id, err := strconv.Atoi(params["id"])
	if err != nil {
		http.Error(w, "ID inválido", http.StatusBadRequest)
		return
	}

	for i, pedido := range pedidos {
		if pedido.ID == id {
			err := json.NewDecoder(r.Body).Decode(&pedidos[i])
			if err != nil {
				http.Error(w, "JSON inválido", http.StatusBadRequest)
				return
			}

			pedidos[i].ID = id

			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(pedidos[i])
			return
		}
	}

	http.NotFound(w, r)
}

func deletarPedido(w http.ResponseWriter, r *http.Request) {
	params := mux.Vars(r)
	id, err := strconv.Atoi(params["id"])
	if err != nil {
		http.Error(w, "ID inválido", http.StatusBadRequest)
		return
	}

	for i, pedido := range pedidos {
		if pedido.ID == id {
			pedidos = append(pedidos[:i], pedidos[i+1:]...)
			w.WriteHeader(http.StatusNoContent)
			return
		}
	}

	http.NotFound(w, r)
}


func main() {

	pedidos = carregarPedidos()

	for _, p := range pedidos {
		if p.ID >= proximoID {
			proximoID = p.ID + 1
		}
	}

	r := mux.NewRouter()

	r.HandleFunc("/pedidos", listarPedidos).Methods("GET")
	r.HandleFunc("/pedidos/{id}", buscarPedido).Methods("GET")
	r.HandleFunc("/pedidos", criarPedido).Methods("POST")
	r.HandleFunc("/pedidos/{id}", atualizarPedido).Methods("PUT")
	r.HandleFunc("/pedidos/{id}", deletarPedido).Methods("DELETE")

	log.Println("API da Vovó rodando em http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", r))
}
