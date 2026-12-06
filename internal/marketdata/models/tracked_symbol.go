package models

import "time"

// TrackedSymbol è la copia locale, in Marketdata, dei simboli che gli utenti seguono.
// Identity resta la fonte di verità: qui si tiene solo ciò che serve a sincronizzare i prezzi
//
// Un simbolo è "attivo" se il suo LastSeenAt è il più recente della tabella, cioè se l'ultima
// scoperta da Identity lo ha riportato. I simboli non più seguiti non vengono cancellati:
// semplicemente non si sincronizzano più, e smettono di consumare richieste al provider
// inoltre fra gli attivi, si sincronizzano solo quelli con NextSyncAt nullo (mai scaricati) o già passato
type TrackedSymbol struct {
	Symbol string `gorm:"size:16;primaryKey"`
	// La FK impedisce di seguire un simbolo che non esiste nel catalogo stocks
	Stock        Stock      `gorm:"foreignKey:Symbol;references:Symbol;constraint:OnDelete:CASCADE"`
	LastSeenAt   time.Time  `gorm:"not null;index"`
	LastSyncedAt *time.Time // nil = prezzi mai scaricati
	NextSyncedAt *time.Time `gorm:"index"` // nil = scarica subito i prezzi
}
