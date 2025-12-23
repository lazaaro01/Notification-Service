# Notification Service (Go)

Um **Notification Service** simples desenvolvido em **Go**, criado com foco em estudo e prática de conceitos fundamentais da linguagem, como **goroutines**, **channels**, **workers em background**, **HTTP API** e **Docker**.

Este projeto simula o envio de notificações (ex: e-mail) de forma assíncrona, utilizando uma fila em memória e processamento em background.

---

## 🚀 Objetivo do Projeto

- Praticar Go de forma prática e realista  
- Entender concorrência com goroutines e channels  
- Construir um serviço HTTP simples  
- Separar responsabilidades (handlers, fila, worker, storage)  
- Dockerizar uma aplicação Go seguindo boas práticas  

---

## 🧠 Conceitos Praticados

- Go Modules  
- `net/http`  
- Goroutines  
- Channels (fila)  
- Worker em background  
- Sincronização com Mutex  
- Estrutura de projeto idiomática em Go  
- Multi-stage build com Docker  

---

## 📁 Estrutura do Projeto

```text
notification-service/
├── cmd/
│   └── api/
│       └── main.go
├── internal/
│   ├── http/
│   │   ├── handlers.go
│   │   └── id.go
│   ├── notification/
│   │   ├── model.go
│   │   ├── queue.go
│   │   └── worker.go
│   └── storage/
│       └── memory.go
├── Dockerfile
├── .dockerignore
├── go.mod
└── README.md