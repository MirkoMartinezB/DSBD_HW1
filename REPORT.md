# Homework 1 — Paper Trading: relazione

**Studente:** _Mirko Martinez Bazan, matricola: 1000084780_ · **Repository:** [github.com/MirkoMartinezB/DSBD_HW1](https://github.com/MirkoMartinezB/DSBD_HW1) · **Tag:** `hw1`

Stack: Go, Gin, GORM, PostgreSQL 17, gRPC/protobuf, Docker Compose. Fonte dei prezzi: Twelve Data (piano gratuito: 8 richieste/minuto, 800/giorno).

## 1. Architettura e scelte progettuali

Ogni microservizio ha la stessa struttura a strati:

`Handler → Service → Repository → PostgreSQL`

| Strato | Responsabilità |
|---|---|
| **Handler** | Strato HTTP (Gin): autenticazione JWT, validazione e contratto di richieste e risposte (struct dedicate), traduzione degli errori in codici HTTP. Nessuna logica di business. |
| **Service** | Logica di business: regole sugli ordini, idempotenza, chiamate agli altri servizi. Non conosce HTTP né SQL e dipende solo da interfacce (definite da chi le usa). |
| **Repository** | Unico strato che parla col database tramite l'ORM GORM: query, upsert, transazioni. |
| **Models** | Strutture dei dati (tabelle, vincoli `CHECK`, indici), condivise dagli strati sopra. Non sono uno strato attraversato dalle richieste. |
| **Database** | PostgreSQL, uno per servizio, che garantisce persistenza e vincoli di integrità. |

Il collegamento fra gli strati avviene in `main`, che crea i componenti e li passa agli strati che li usano trasmite *dependency injection*.

**Contesto e dati della richiesta tra gli strati.** Il `gin.Context` vive solo nell'Handler. Ogni strato riceve ciò che gli serve in forma esplicita:

| Passaggio | Cosa viaggia |
|---|---|
| Middleware → Handler | Il middleware JWT verifica il token e salva l'identità dell'utente nel `gin.Context` (chiave `userID`); l'Handler la legge da lì. Tutte le richieste, eccetto `registrazione e login` richiedono la presenza di un `JWT` valido. |
| Handler → Service | `c.Request.Context()`, cioè il `context.Context` standard di Go, più parametri espliciti (`userID`, simbolo, date) o una struct già validata. Il `gin.Context` non scende oltre l'Handler, perciò il Service non dipende da Gin. |
| Service → Repository | Lo stesso `context.Context`, che il Repository passa a GORM: una query o una transazione si interrompono se il client chiude la connessione. |
| Service → altri servizi (gRPC) | Il contesto della richiesta con un timeout più breve (`WithTimeout`: 2 s verso Marketdata, 3 s verso Identity). Se il client si disconnette, la chiamata remota viene annullata. |


| Servizio | Responsabilità |
|---|---|
| **Identity** | Registrazione e login (bcrypt, JWT HS256), favoriti di ogni utente. Server gRPC `FavoriteSymbols`. |
| **Marketdata** | Catalogo dei titoli, prezzi giornalieri OHLCV, sincronizzazione con la fonte esterna (`SDK Twelvedata`). Server gRPC `StockCatalog` (`ValidateSymbol`, `GetLastPrice`). |
| **Trading** | Balance, posizioni, ordini di acquisto/vendita.  |

**Invarianti e requisiti richiesti**

Il sistema deve garantire, anche con richieste concorrenti e ripetute:

| Invariante | Come è garantita |
|---|---|
| **1.** Cash e quantità per simbolo mai negativi | Vincoli `CHECK` del database (`saldo >= 0`, `quantity >= 0`) e aggiornamenti atomici |
| **2.** Un ordine modifica il portafoglio al più una volta, anche se rinviato | `Idempotency-Key` obbligatoria e indice univoco `(utente, chiave)`, nella stessa transazione della modifica |
| **3.** Cash = capitale iniziale − acquisti eseguiti + vendite eseguite | Ogni movimento, capitale iniziale compreso, è un ordine registrato nella stessa transazione |

**Decisioni principali**

1. **Orders, Balance e Positions sono gestiti da un solo servizio (Trading).** L'inserimento di un ordine è gestito in modo `ACID` tramite una transazione comune a `orders, balance e positions`, questa è una transazione locale. Le invarianti 1–3 diventano vincoli del database, inoltre il metodo `PlaceOrder` del servizio *orders* permette di procedere con un nuovo ordine quando i vincoli su `idempotency key, giacenza, saldo, simbolo` sono rispettati.  
2. **I Favorites e Users sono gestiti da un solo servizio (Identity). Marketdata ricava tramite gRPC i simboli seguiti.** I favoriti sono dati dell'utente (si cancellano con lui). Marketdata possiede solo dati di mercato. L'aggiunta di un favorito è validata tramite l'uso del catalogo *locale* di Marketdata, inoltre Marketdata aggiorna il prezzo solo dei titoli seguiti dagli utenti. Costo: Identity e Marketdata si chiamano a vicenda, con consistenza finale (polling ogni 15 s). La dipendenza è "leggera": nessun servizio ne richiede un altro per avviarsi e ciascuno continua a lavorare se l'altro è giù, l'aggiunta di questo (lieve) accoppiamento fra i servizi è dovuto al fatto di voler limitare il numero di chiamate verso il servizio esterno.  
3. **Il Balance non nasce al primo accesso, ma con la prima richiesta al servizio Trading.** Un middleware di Trading crea il `signing bonus` se manca (l'operazione è resa idempotente tramite l'uso di una chiave specifica) donando all'utente 10'000 USD di saldo. Evitando così una transazione distribuita fra la registrazione di un nuovo utente e la creazione del suo balance. 
4. **Registro a causali.** Ogni movimento è un *ordine* con una causale che fissa il segno su cash e posizione (Signing Bonus +cash; BUY −cash/+qty; SELL +cash/−qty). Anche il capitale iniziale è un ordine (simbolo `$CASH`, chiave fissa `signing-bonus`). L'invariante 3 si verifica con una query: `SUM(total × segno_cash) = saldo`.
5. **Igiene.** Tre database PostgreSQL separati con volumi dedicati; `/healthz` e `/readyz` con healthcheck Docker; log per servizio; graceful shutdown tramite SIGTERM in 10 s.

## 2. Chiamate remote e idempotenza

| Chiamata | Timeout | Retry | Se fallisce |
|---|---|---|---|
| Client → `POST /orders` (HTTP) | server 15 s | **il client, con la stessa `Idempotency-Key`**, solo dopo un errore 5xx o un timeout | `503` Marketdata non raggiungibile; `500` errore interno: l'esito può essere ignoto, il rinvio con la stessa chiave è sicuro. `4xx` richiesta rifiutata, nessuna modifica: `400` dati non validi (simbolo, causale (`BUY, SELL`), quantità, chiave), `404` simbolo ignoto, `409` stessa chiave con ordine diverso, `422` fondi o quantità insufficienti o prezzo non disponibile |
| Trading → Marketdata gRPC (`ValidateSymbol`, `GetLastPrice`) | 2 s | nessuno (sola lettura: ripete il client, con la stessa `Idempotency-Key`) | `503` Marketdata non raggiungibile o in timeout; `404` simbolo ignoto; `422` prezzo non ancora disponibile. Nessun ordine viene scritto |
| Identity → Marketdata gRPC (`ValidateSymbol`) | 3 s | nessuno (ripete il client) | `503` catalogo non raggiungibile; `404` simbolo ignoto; `400` simbolo malformato. In tutti i casi il favorito non viene aggiunto |
| Marketdata → Identity gRPC (`ListPopularFavoriteSymbols`) | 3 s | il ciclo si ripete ogni 15 s | l'errore è registrato nel log e l'elenco dei simboli seguiti resta quello dell'ultimo ciclo riuscito: i prezzi di quei simboli continuano a essere scaricati |
| Marketdata → Twelve Data (HTTPS) | SDK | fino a 3 tentativi con pausa crescente; nessun tentativo se il simbolo non esiste o il limite di richieste è superato | il simbolo resta "da aggiornare" e viene riprovato al ciclo successivo (60 s); sul limite di richieste il ciclo si ferma. |

**Semantica.** Il client può reinviare un ordine finché non riceve una risposta (consegna *at-least-once*); il ricevente è idempotente, quindi l'effetto è unico. Dopo un timeout dall'esito ignoto basta ripetere la richiesta con la stessa chiave: restituisce lo stesso ordine (`200`, `replayed: true`).

**Operazioni idempotenti.** `POST /orders` (chiave obbligatoria per utente, max 64 caratteri; la stessa chiave con un ordine diverso dà `409`); capitale iniziale (chiave riservata `signing-bonus`, `ON CONFLICT DO NOTHING`); upsert di prezzi, titoli e simboli seguiti; aggiunta di un favorito (indice univoco `(utente, simbolo)`, il duplicato non è un errore).


## 3. Richieste concorrenti

| Conflitto | Chi decide |
|---|---|
| Due ordini con la stessa chiave in parallelo | Indice univoco `(user_id, idempotency_key)`: il secondo `INSERT` attende il commit del primo, poi vede il conflitto e fa replay. Il balance e le position cambiano solo una volta sola. |
| Due ordini diversi sullo stesso saldo | `UPDATE balances SET saldo = saldo + Δ` atomico: la riga è bloccata finché la prima transazione non termina, la seconda richiesta aspetta e riparte dal valore confermato (niente *dirty write* né *lost update*). L'invariante `1` è garantita da `CHECK (saldo >= 0)`: l'ordine che porterebbe il saldo sotto zero viene rifiutato e va in rollback. |
| Due vendite sulla stessa posizione | `UPDATE ... WHERE quantity >= q` e `CHECK (quantity >= 0)`; nessuna riga aggiornata → quantità insufficiente. |
| Due prime richieste dello stesso nuovo utente | `Create ... DO NOTHING` sul saldo e chiave fissa per il bonus: un solo accredito. |
| Sincronizzazione prezzi | Uno slot (canale da 1) serializza catalogo e prezzi verso la fonte; gli upsert sono idempotenti. |

L'ordine dei blocchi è sempre lo stesso (ordine → saldo → posizione): niente deadlock fra transazioni. **Invarianti:** (1) i `CHECK` del database; (2) chiave univoca nella stessa transazione della modifica; (3) ogni movimento è un ordine registrato nella stessa transazione, quindi `saldo = 10000 − acquisti + vendite` per costruzione.

## 4. Fonte esterna

- **Frequenza.** Catalogo: 1 chiamata al giorno dopo la chiusura (subito al primo avvio, con ritentativi da 30 s fino a 10 min). Prezzi: 1 chiamata per simbolo seguito al giorno, dopo le 16:30 di New York (chiusura + 30 minuti) nei giorni feriali; `outputsize = 100` porta lo storico recente nella stessa chiamata, senza costi aggiuntivi. Pausa di 8 s fra due chiamate: al massimo 7,5 al minuto.
- **Capacità.** 800 − 1 chiamate/giorno → circa 790 simboli distinti. Un nuovo simbolo ha `next_sync_at` nullo e viene scaricato al ciclo successivo (60 s); N simboli nuovi richiedono circa N/8 minuti. Validare un favorito non chiama la fonte.
- **Se la raccolta fallisce.** Un simbolo che fallisce non blocca gli altri e viene riprovato al ciclo successivo; il limite di richieste interrompe il ciclo corrente e si riprende al minuto seguente. **Se salta un giorno** i prezzi vecchi restano disponibili e il primo successo successivo, con la finestra di 100 giorni, colma il buco (gli upsert sono idempotenti).
- **Come se ne accorge il client.** Ogni prezzo porta la data della chiusura: `price_at` in `/positions`, `datetime` in `/prices/latest`. Un ordine su un simbolo senza prezzi è rifiutato con `422`. Non c'è un indicatore esplicito di "dato vecchio".

## 5. Limiti noti e scelte consapevoli

- **Ordini rifiutati non memorizzati.** Un ordine rifiutato (fondi o quantità insufficienti) provoca il rollback, ordine compreso: il client riceve `422`, ma l'esito non è salvato. La causale `REJECTED` (segni 0 e 0 su saldo e posizione) è già prevista nella tabella delle causali, ma non è ancora usata, un ordine rifiutato andrebbe scritto con questa causale in una transazione separata da quella annullata, mantenendo l'invariante 3, perché non modifica né cash né quantità.
- **Cancellazione utente non implementata.** Politica prevista: i dati di Trading (balance, positions e ordini) si conservano, perché sono un registro; la cancellazione blocca solo l'accesso.
- **Non implementati:** media delle chiusure degli ultimi N giorni; identificativo di richiesta fra servizi; contatore giornaliero delle chiamate alla fonte; festività di borsa (si saltano solo i fine settimana).
- **Replay e Marketdata.** Il prezzo si legge prima di controllare la chiave: con Marketdata giù, anche una ripetizione riceve `503`.
- **Sicurezza.** Chiave JWT simmetrica condivisa (chi verifica può firmare); gRPC interno senza TLS né autenticazione, solo nella rete Docker.