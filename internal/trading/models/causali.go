package models

const (
	CausaleSigningBonus  int64 = 1
	CausaleBuy           int64 = 2
	CausaleSell          int64 = 3
	CausaleRettificaBuy  int64 = 4
	CausaleRettificaSell int64 = 5
)

// Causale decodifica il tipo di ordine. SegnoBalance è l'effetto sul saldo (±1);
// SegnoPosition quello sulla quantità dei simboli posseduta, può essere 0, 1 o - 1.
type Causale struct {
	ID            int64  `gorm:"primaryKey;autoIncrement:false"`
	Descrizione   string `gorm:"size:32;not null;uniqueIndex"`
	SegnoBalance  int64  `gorm:"not null"`
	SegnoPosition int64  `gorm:"not null"`
}

// Causali sono precaricate all'avvio
var Causali = []Causale{
	{ID: CausaleSigningBonus, Descrizione: "Signing Bonus", SegnoBalance: 1, SegnoPosition: 0},
	{ID: CausaleBuy, Descrizione: "BUY", SegnoBalance: -1, SegnoPosition: 1},
	{ID: CausaleSell, Descrizione: "SELL", SegnoBalance: 1, SegnoPosition: -1},
	{ID: CausaleRettificaBuy, Descrizione: "Rettifica Buy", SegnoBalance: 1, SegnoPosition: -1},
	{ID: CausaleRettificaSell, Descrizione: "Rettifica Sell", SegnoBalance: -1, SegnoPosition: 1},
}
