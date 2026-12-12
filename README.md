# HW1 - Paper Trading
 
Applicazione a microservizi che simula la compravendita di titoli azionari a prezzi di mercato reali. Homework 1 sviluppato da *Mirko Martinez Bazan* per il corso *Distributed Systems and Big Data* (LM-32, Università di Catania). 
Tre servizi in Go, ciascuno con il proprio database PostgreSQL, vengono avviati da un solo file Compose. Le scelte progettuali sono nella relazione [`REPORT.md`](REPORT.md).
 
| Servizio | Cosa fa | Immagine | Porta sull'host | Comunicazione interna | Volume |
| --- | --- | --- | --- | --- | --- |
| identity | Registrazione, login (JWT), favoriti | costruita da `deploy/docker/service.Dockerfile` (`SERVICE=identity`) | 8081 | gRPC `9090` (server `FavoriteSymbols`) | |
| marketdata | Catalogo titoli e prezzi giornalieri da Twelve Data | come sopra (`SERVICE=marketdata`) | 8082 | gRPC `9091` (server `StockCatalog`) | |
| trading | Portafoglio, posizioni, ordini di acquisto e vendita | come sopra (`SERVICE=trading`) | 8083 | solo client gRPC | |
| identity-db | Database di Identity | `postgres:17-alpine` | 5433 | | `identity-db-data` |
| marketdata-db | Database di Marketdata | `postgres:17-alpine` | 5434 | | `marketdata-db-data` |
| trading-db | Database di Trading | `postgres:17-alpine` | 5435 | | `trading-db-data` |
 
Le porte gRPC non sono pubblicate, quindi sono raggiungibili solo dentro la rete di Compose. 
Le porte dei database sono aperte sull'host per permettere chiamate dirette dall'esterno (si possono togliere senza effetti sui servizi).
 
## Come comunicano i servizi
 

- **trading → marketdata**: `ValidateSymbol` e `GetLastPrice` a ogni ordine.
- **identity → marketdata**: `ValidateSymbol` quando si aggiunge un favorito.
- **marketdata → identity**: `ListPopularFavoriteSymbols` ogni 15 s, per scaricare i prezzi solo dei simboli seguiti da qualcuno (la fonte esterna ammette 8 richieste al minuto e 800 al giorno).
- **marketdata → Twelve Data**: il catalogo dei titoli si aggiorna una volta al giorno, dopo la chiusura del mercato (subito, se l'archivio è vuoto). Ogni 60 s Marketdata cerca i simboli seguiti dagli utenti i cui prezzi non sono mai stati scaricati o sono scaduti (`next_sync_at` nullo o passato) e li scarica con una chiamata per simbolo, una ogni 8 s circa, per rispettare il limite di 8 richieste al minuto.
 
Nessun servizio richiede un altro per avviarsi, le connessioni gRPC si aprono alla prima chiamata, e se un servizio è giù l'altro continua a rispondere (con `503` dove serve il dato mancante).
 
## Prerequisiti
 
Docker Engine con il plugin Compose, oppure Docker Desktop, e `curl`. Non servono Go né PostgreSQL sull'host. Serve una API key gratuita di [Twelve Data](https://twelvedata.com). La prima build scarica `golang:1.26-alpine` e i moduli Go; il primo avvio scarica `postgres:17-alpine`.
 
## Le immagini
 
Un solo Dockerfile, [`deploy/docker/service.Dockerfile`](deploy/docker/service.Dockerfile), serve per tutti e tre i servizi; quello da compilare si sceglie con l'argomento `SERVICE`.
 
```dockerfile
# Fase 1: compilazione
FROM golang:1.26-alpine AS build
ARG SERVICE
WORKDIR /src
 
# Prima l'elenco dei moduli, poi i moduli
COPY go.mod go.sum ./
RUN go mod download
 
# Il codice, poi il binario del servizio scelto
COPY . .
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/app ./cmd/${SERVICE}
 
# Fase 2: immagine finale, piccola
FROM alpine:3.22
RUN apk --no-cache add ca-certificates && adduser -D -u 10001 app
USER app
WORKDIR /app
COPY --from=build /out/app /app/app
EXPOSE 8080
ENTRYPOINT ["/app/app"]
```
 
- **Build in due fasi**: il compilatore Go resta nella prima fase, l'immagine finale contiene solo il binario su Alpine.
- **Cache dei livelli**: `go.mod` e `go.sum` sono copiati e scaricati prima del codice, quindi una modifica al codice riusa il livello dei moduli.
- **Utente non root**: il processo gira come utente `app`. `ca-certificates` serve per le chiamate HTTPS a Twelve Data.
- **`ENTRYPOINT` in forma exec**: il binario è il primo processo del container e riceve il segnale di `docker stop`, così può chiudersi in modo ordinato.
- **`.dockerignore`** esclude `.env`, `.git`, `.idea` e `README.md` dal contesto di build, in modo che i segreti non finiscano nelle immagini.
 
## Avvio
 
Dalla cartella del progetto:
 
```bash
cp .env.example .env          # poi compila .env (vedi sotto)
docker compose up -d --build  # costruisce le tre immagini e avvia sei container
docker compose ps             # i sei container devono risultare Up (healthy)
```
 
In `.env` imposta almeno:
 
- `JWT_KEY`: stringa casuale di **almeno 32 caratteri**, uguale per tutti i servizi (Compose la passa a tutti);
- `APIKEY_TWELVE_DATA`: la tua chiave;
- `IDENTITY_POSTGRES_PASSWORD`, `MARKETDATA_POSTGRES_PASSWORD`, `TRADING_POSTGRES_PASSWORD`;
- `*_POSTGRES_DB` deve contenere **solo il nome** del database (`identity`, `marketdata`, `trading`), non una stringa di connessione.
 
Verifica che i servizi siano pronti (devono rispondere `200`):
 
```bash
curl -i localhost:8081/readyz
curl -i localhost:8082/readyz
curl -i localhost:8083/readyz
```
 
**Primo avvio.** Il catalogo dei titoli viene scaricato in background e può richiedere qualche minuto. Finché è vuoto, aggiungere un favorito risponde `503`. I prezzi di un simbolo arrivano dopo che un utente lo ha messo tra i favoriti (entro circa uno o due minuti): prima di allora un ordine su quel simbolo risponde `422`.
 
Cosa imposta `docker-compose.yml`:
 
- **Volumi**: ogni database conserva i dati in un volume con nome (`paper-trading_identity-db-data`, ...), che sopravvive ai container.
- **Health check**: ogni servizio parte solo quando il suo database è `healthy` (`pg_isready`). `depends_on` da solo aspetterebbe soltanto che il container sia avviato, non che PostgreSQL accetti connessioni. I servizi hanno a loro volta un health check su `/readyz`.
- **Rete**: tutti i container stanno nella rete predefinita del progetto e si chiamano per nome di servizio (`marketdata:9091`, `identity:9090`, `identity-db:5432`).
- **Database separati**: tre istanze PostgreSQL, ciascuna con il proprio utente e il proprio volume. Nessun servizio legge le tabelle di un altro.
- **Variabili obbligatorie**: se manca `JWT_KEY`, `APIKEY_TWELVE_DATA` o una password, Compose si ferma prima di creare qualsiasi cosa, con un messaggio che dice quale.
- **Riavvio**: `restart: unless-stopped` fa ripartire un container che termina con errore.
 
## Prova dei servizi

Il modo più semplice è la collezione Postman
[`docs/PaperTrading.postman_collection.json`](docs/PaperTrading.postman_collection.json):

1. In Postman: *Import* e scegli il file.
2. Esegui in ordine: `1-Identity → Register`, `Login` (salva il token da sola), poi `Add favorite` con `AAPL`.
3. Quando `Marketdata → Latest prices` restituisce un prezzo, esegui `Trading → Create order`
   e poi di nuovo la stessa richiesta: la seconda risponde `200` con `"replayed": true`.
 
### Verifica delle invarianti
 
Il cash di ogni utente deve coincidere con la somma dei movimenti registrati (capitale iniziale, acquisti, vendite). Saldi e quantità non negativi sono garantiti dai vincoli `CHECK` del database.
 
```bash
docker compose exec trading-db psql -U trading -d trading -c "
SELECT b.user_id, b.saldo,
       COALESCE(SUM(o.total * c.segno_balance), 0) AS atteso
FROM balances b
LEFT JOIN orders o ON o.user_id = b.user_id
LEFT JOIN causales c ON c.id = o.causale_id
GROUP BY b.user_id, b.saldo;"
```
 
`saldo` e `atteso` devono essere uguali.
 
## API
 
Tutte le rotte, tranne `register`, `login` e gli health check, richiedono `Authorization: Bearer <access_token>`. L'utente è sempre quello del token: nessun endpoint accetta un `user_id` dal client.
 
**Identity** (`localhost:8081`)
 
| Metodo | Rotta | Descrizione |
| --- | --- | --- |
| POST | `/auth/register` | `{"email","password" (min 8),"full_name"}` → `201` |
| POST | `/auth/login` | `{"email","password"}` → `200` con `access_token` (validità 2 h) |
| GET | `/favorites` | favoriti dell'utente |
| POST | `/favorites` | `{"symbol":"AAPL"}` → `204` (ripetibile); `404` simbolo ignoto, `503` catalogo non pronto |
| DELETE | `/favorites/:symbol` | rimuove un favorito → `204` |
 
**Marketdata** (`localhost:8082`)
 
| Metodo | Rotta | Descrizione |
| --- | --- | --- |
| GET | `/stocks?name=` | elenco dei titoli (filtro per nome opzionale) |
| GET | `/stocks/:symbol` | un titolo |
| GET | `/prices/latest?symbols=AAPL,MSFT` | ultima chiusura con la sua data (max 50 simboli) |
| GET | `/prices?symbols=AAPL&date=YYYY-MM-DD` | prezzi di un giorno |
| GET | `/prices/period?symbols=AAPL&begin=YYYY-MM-DD&end=YYYY-MM-DD` | prezzi in un periodo |
 
**Trading** (`localhost:8083`)
 
| Metodo | Rotta | Descrizione |
| --- | --- | --- |
| GET | `/balance` | saldo (cash) |
| GET | `/positions`, `/positions/:symbol` | titoli posseduti con ultimo prezzo e valore |
| POST | `/orders` | `{"symbol","side":"BUY"\|"SELL","quantity"}`; **richiede `Idempotency-Key`** (max 64 caratteri) |
| GET | `/orders` | tutti gli ordini (incluso il movimento iniziale, `SIGNING_BONUS`) |
| GET | `/orders/period?begin=&end=` | ordini in un periodo (date `YYYY-MM-DD`) |
| GET | `/orders/symbols/:symbol` | ordini di un simbolo |
| GET | `/orders/symbols/:symbol/period?begin=&end=` | ordini di un simbolo in un periodo |
 
Risposte di `POST /orders`: `201` eseguito; `200` con `"replayed": true` se la chiave era già stata usata; `409` stessa chiave con un ordine diverso; `422` fondi o quantità insufficienti, o prezzo non disponibile; `404` simbolo ignoto; `400` richiesta non valida; `503` Marketdata non raggiungibile.
 
## Configurazione
 
Variabili da impostare in `.env` (vedi `.env.example`):
 
| Variabile | Usata da | Significato |
| --- | --- | --- |
| `JWT_KEY` | tutti | chiave HS256 condivisa, almeno 32 caratteri (obbligatoria) |
| `JWT_ISSUER`, `JWT_AUDIENCE` | tutti | default `hw1-identity`, `hw1-services` |
| `JWT_TTL` | identity | durata del token, default `2h` |
| `APIKEY_TWELVE_DATA` | marketdata | chiave della fonte esterna (obbligatoria) |
| `STOCK_EXCHANGE`, `STOCK_TYPE` | marketdata | titoli da seguire, default `NASDAQ`, `common stock` |
| `TIME_SERIES_SAMPLING_INTERVAL` | marketdata | default `1day` |
| `*_POSTGRES_DB`, `*_POSTGRES_USER`, `*_POSTGRES_PASSWORD` | i tre database | nome (default = nome del servizio), utente e password (obbligatoria) |
 
Valori che imposta `docker-compose.yml` da sé, senza che tu li scriva in `.env`:
 
| Variabile | Servizio | Valore |
| --- | --- | --- |
| `IDENTITY_DATABASE_DSN` | identity | `host=identity-db … port=5432 sslmode=disable` (utente, password e nome dal `.env`) |
| `MARKETDATA_DATABASE_DSN` | marketdata | `host=marketdata-db … port=5432 sslmode=disable` |
| `TRADING_DATABASE_DSN` | trading | `host=trading-db … port=5432 sslmode=disable` |
| `MARKETDATA_GRPC_TARGET` | identity, trading | `marketdata:9091` |
| `IDENTITY_GRPC_TARGET` | marketdata | `identity:9090` |
 
Compose sostituisce le `${…}` con i valori del `.env` prima di creare i container; `docker compose config` mostra il risultato.
 
## Struttura
 
```text
.
├── .env.example
├── .dockerignore
├── .gitignore
├── README.md
├── REPORT.md
├── docker-compose.yml
├── go.mod, go.sum
├── api/proto/              # definizioni protobuf (identity, marketdata)
├── gen/                    # codice gRPC generato
├── cmd/
│   ├── identity/           # main di ciascun servizio
│   ├── marketdata/
│   └── trading/
├── internal/
│   ├── identity/           # models, repository, service, http, grpcserver
│   ├── marketdata/         # + sincronizzazione con Twelve Data
│   ├── trading/
│   └── shared/             # client gRPC di Marketdata, gestione JWT
├── deploy/docker/
│   └── service.Dockerfile  # unico per i tre servizi
└── docs/
    └── PaperTrading.postman_collection.json
```
 
Per rigenerare il codice gRPC servono `protoc`, `protoc-gen-go` e `protoc-gen-go-grpc`:
 
```bash
protoc --go_out=. --go_opt=module=github.com/MirkoMartinezB/DSBD_HW1 \
  --go-grpc_out=. --go-grpc_opt=module=github.com/MirkoMartinezB/DSBD_HW1 \
  api/proto/marketdata/v1/catalog.proto api/proto/identity/v1/favorites.proto
```
 