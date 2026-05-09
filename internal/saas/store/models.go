package store

import (
	"time"

	"gorm.io/gorm"
)

// User represents a registered user with subscription info.
type User struct {
	gorm.Model
	Email        string `gorm:"uniqueIndex;not null"`
	PasswordHash string `gorm:"not null"`
	Role         string `gorm:"default:user"` // user | admin
	Plan         string `gorm:"default:free"` // free | pro | enterprise
}

// StrategyTemplate is a registered strategy blueprint.
type StrategyTemplate struct {
	gorm.Model
	StrategyID  string `gorm:"uniqueIndex;not null"` // e.g. "sigmoid-btc-v1"
	Name        string `gorm:"not null"`
	Version     string `gorm:"not null"`
	IsSpot      bool   `gorm:"not null;default:true"`
	Description string
	Manifest    []byte `gorm:"type:jsonb"` // JSON blob of strategy metadata
}

// StrategyInstance binds a template to a user with running state.
type StrategyInstance struct {
	gorm.Model
	UserID     uint   `gorm:"not null;index"`
	TemplateID uint   `gorm:"not null;index"`
	Name       string `gorm:"not null"`
	Symbol     string `gorm:"not null;default:BTCUSDT"`
	Status     string `gorm:"not null;default:STOPPED"` // RUNNING | STOPPED | ERROR

	User     User             `gorm:"foreignKey:UserID"`
	Template StrategyTemplate `gorm:"foreignKey:TemplateID"`
}

// PortfolioState is the account snapshot for an instance.
type PortfolioState struct {
	gorm.Model
	InstanceID           uint    `gorm:"uniqueIndex;not null"`
	USDTBalance          float64 `gorm:"not null;default:0"`
	DeadBTC              float64 `gorm:"not null;default:0"`
	FloatBTC             float64 `gorm:"not null;default:0"`
	ColdSealedBTC        float64 `gorm:"not null;default:0"`
	TotalEquity          float64 `gorm:"not null;default:0"`
	LastProcessedBarTime int64   `gorm:"not null;default:0"` // Unix ms of last processed bar

	Instance StrategyInstance `gorm:"foreignKey:InstanceID"`
}

// RuntimeState holds persisted strategy runtime state as JSON.
type RuntimeState struct {
	gorm.Model
	InstanceID uint   `gorm:"uniqueIndex;not null"`
	StateJSON  []byte `gorm:"type:jsonb"`

	Instance StrategyInstance `gorm:"foreignKey:InstanceID"`
}

// SpotLot represents a position lot with three-state semantics.
type SpotLot struct {
	gorm.Model
	InstanceID   uint    `gorm:"not null;index"`
	LotType      string  `gorm:"not null"` // DEAD_STACK | FLOATING | COLD_SEALED
	Amount       float64 `gorm:"not null"`
	CostPrice    float64 `gorm:"not null"`
	IsColdSealed bool    `gorm:"not null;default:false"`

	Instance StrategyInstance `gorm:"foreignKey:InstanceID"`
}

// TradeRecord is a filled trade record.
type TradeRecord struct {
	gorm.Model
	InstanceID    uint    `gorm:"not null;index"`
	ClientOrderID string  `gorm:"uniqueIndex;not null"`
	Action        string  `gorm:"not null"` // BUY | SELL
	Engine        string  `gorm:"not null"` // MACRO | MICRO
	Symbol        string  `gorm:"not null"`
	FilledQty     float64 `gorm:"not null"`
	FilledPrice   float64 `gorm:"not null"`
	Fee           float64 `gorm:"not null;default:0"`

	Instance StrategyInstance `gorm:"foreignKey:InstanceID"`
}

// SpotExecution tracks order execution lifecycle.
type SpotExecution struct {
	gorm.Model
	InstanceID    uint   `gorm:"not null;index"`
	ClientOrderID string `gorm:"uniqueIndex;not null"`
	Action        string `gorm:"not null"` // BUY | SELL
	Engine        string `gorm:"not null"` // MACRO | MICRO
	LotType       string `gorm:"not null"` // DEAD_STACK | FLOATING
	Symbol        string `gorm:"not null"`
	AmountUSDT    string // For BUY orders
	QtyAsset      string // For SELL orders
	Status        string `gorm:"not null;default:pending"` // pending | filled | failed

	// Filled by DeltaReport
	FilledQty   float64
	FilledPrice float64
	Fee         float64
	FilledAt    *time.Time

	Instance StrategyInstance `gorm:"foreignKey:InstanceID"`
}

// AuditLog records system events for traceability.
type AuditLog struct {
	gorm.Model
	InstanceID uint   `gorm:"index"`
	UserID     uint   `gorm:"index"`
	EventType  string `gorm:"not null;index"` // e.g. HARD_RELEASE, TRADE_SENT, GENE_PROMOTED
	Payload    []byte `gorm:"type:jsonb"`
}

// GeneRecord stores evolved parameter packs.
type GeneRecord struct {
	gorm.Model
	StrategyID   string  `gorm:"not null;index"`
	Role         string  `gorm:"not null;index"` // challenger | champion | retired
	ParamPack    []byte  `gorm:"type:jsonb;not null"`
	ScoreTotal   float64 `gorm:"not null;default:0"`
	MaxDrawdown  float64 `gorm:"not null;default:0"`
	WindowScores []byte  `gorm:"type:jsonb"` // JSON array of per-window scores
	ActivatedAt  *time.Time
}

// EvolutionTask tracks a GA evolution job.
type EvolutionTask struct {
	gorm.Model
	StrategyID   string  `gorm:"not null;index"`
	Status       string  `gorm:"not null;default:pending"` // pending | running | completed | failed
	Progress     float64 `gorm:"not null;default:0"`       // 0.0 to 1.0
	CurrentGen   int     `gorm:"not null;default:0"`
	BestScore    float64 `gorm:"not null;default:0"`
	ConfigJSON   []byte  `gorm:"type:jsonb"`
	ResultGeneID *uint   // FK to GeneRecord if completed
	ErrorMessage string
	CompletedAt  *time.Time
}

// KLine stores historical candlestick data.
type KLine struct {
	gorm.Model
	Symbol   string  `gorm:"not null;index:idx_kline_unique,unique"`
	Interval string  `gorm:"not null;index:idx_kline_unique,unique"` // 1h
	OpenTime int64   `gorm:"not null;index:idx_kline_unique,unique"` // Unix ms
	Open     float64 `gorm:"not null"`
	High     float64 `gorm:"not null"`
	Low      float64 `gorm:"not null"`
	Close    float64 `gorm:"not null"`
	Volume   float64 `gorm:"not null"`
}

// AllModels returns all model types for AutoMigrate.
func AllModels() []interface{} {
	return []interface{}{
		&User{},
		&StrategyTemplate{},
		&StrategyInstance{},
		&PortfolioState{},
		&RuntimeState{},
		&SpotLot{},
		&TradeRecord{},
		&SpotExecution{},
		&AuditLog{},
		&GeneRecord{},
		&EvolutionTask{},
		&KLine{},
	}
}
