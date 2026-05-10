// Package instance implements the strategy instance lifecycle manager.
package instance

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"go.uber.org/zap"
	"gorm.io/gorm"

	"github.com/KeLeQuantSaas/KeLeQuantSaas/internal/quant"
	"github.com/KeLeQuantSaas/KeLeQuantSaas/internal/saas/store"
	"github.com/KeLeQuantSaas/KeLeQuantSaas/internal/saas/ws"
	sigmoid_btc "github.com/KeLeQuantSaas/KeLeQuantSaas/internal/strategies/sigmoid_btc"
)

// Manager handles the lifecycle and tick execution of strategy instances.
type Manager struct {
	db     *gorm.DB
	hub    *ws.Hub
	logger *zap.Logger
}

// NewManager creates a new instance Manager.
func NewManager(db *gorm.DB, hub *ws.Hub, logger *zap.Logger) *Manager {
	return &Manager{
		db:     db,
		hub:    hub,
		logger: logger,
	}
}

// CreateInstance creates a new strategy instance with its supporting records.
func (m *Manager) CreateInstance(userID, templateID uint, name, symbol string, initialUSDT float64) (*store.StrategyInstance, error) {
	inst := store.StrategyInstance{
		UserID:     userID,
		TemplateID: templateID,
		Name:       name,
		Symbol:     symbol,
		Status:     "STOPPED",
	}

	err := m.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(&inst).Error; err != nil {
			return fmt.Errorf("create instance: %w", err)
		}

		ps := store.PortfolioState{
			InstanceID:  inst.ID,
			USDTBalance: initialUSDT,
		}
		if err := tx.Create(&ps).Error; err != nil {
			return fmt.Errorf("create portfolio state: %w", err)
		}

		rs := store.RuntimeState{
			InstanceID: inst.ID,
			StateJSON:  []byte("{}"),
		}
		if err := tx.Create(&rs).Error; err != nil {
			return fmt.Errorf("create runtime state: %w", err)
		}

		return nil
	})
	if err != nil {
		return nil, err
	}
	return &inst, nil
}

// StartInstance sets the instance status to RUNNING.
func (m *Manager) StartInstance(instanceID uint) error {
	return m.db.Model(&store.StrategyInstance{}).Where("id = ?", instanceID).
		Update("status", "RUNNING").Error
}

// StopInstance sets the instance status to STOPPED.
func (m *Manager) StopInstance(instanceID uint) error {
	return m.db.Model(&store.StrategyInstance{}).Where("id = ?", instanceID).
		Update("status", "STOPPED").Error
}

// DeleteInstance soft-deletes the instance (gorm.Model handles soft delete).
func (m *Manager) DeleteInstance(instanceID uint) error {
	return m.db.Delete(&store.StrategyInstance{}, instanceID).Error
}

// ConvertKLines converts store.KLine records to quant.Bar slices.
func ConvertKLines(klines []store.KLine) []quant.Bar {
	bars := make([]quant.Bar, len(klines))
	for i, k := range klines {
		bars[i] = quant.Bar{
			OpenTime: k.OpenTime,
			Open:     k.Open,
			High:     k.High,
			Low:      k.Low,
			Close:    k.Close,
			Volume:   k.Volume,
		}
	}
	return bars
}

// Tick runs a single strategy evaluation cycle for the given instance.
func (m *Manager) Tick(ctx context.Context, inst *store.StrategyInstance) error {
	logger := m.logger.With(zap.Uint("instance_id", inst.ID), zap.String("symbol", inst.Symbol))

	// 1. Load KLines from DB
	var klines []store.KLine
	if err := m.db.WithContext(ctx).
		Where("symbol = ? AND interval = ?", inst.Symbol, "1h").
		Order("open_time ASC").
		Find(&klines).Error; err != nil {
		return fmt.Errorf("load klines: %w", err)
	}
	if len(klines) == 0 {
		logger.Warn("no klines available")
		return nil
	}

	// 2. Check if already processed latest bar
	latestOpenTime := klines[len(klines)-1].OpenTime

	var portfolio store.PortfolioState
	if err := m.db.WithContext(ctx).Where("instance_id = ?", inst.ID).First(&portfolio).Error; err != nil {
		return fmt.Errorf("load portfolio state: %w", err)
	}

	if latestOpenTime <= portfolio.LastProcessedBarTime {
		logger.Debug("bar already processed, skipping", zap.Int64("bar_time", latestOpenTime))
		return nil
	}

	// 3. Load RuntimeState
	var runtimeState store.RuntimeState
	if err := m.db.WithContext(ctx).Where("instance_id = ?", inst.ID).First(&runtimeState).Error; err != nil {
		return fmt.Errorf("load runtime state: %w", err)
	}

	// 4. Load champion gene
	var gene store.GeneRecord
	var params sigmoid_btc.Params
	err := m.db.WithContext(ctx).
		Where("strategy_id = ? AND role = ?", sigmoid_btc.StrategyID, "champion").
		Order("created_at DESC").
		First(&gene).Error
	if err != nil {
		// 5. No champion found — use defaults
		logger.Debug("no champion gene found, using default params")
		params = sigmoid_btc.DecodeParams(nil)
	} else {
		params = sigmoid_btc.DecodeParams(gene.ParamPack)
	}

	// 6. Build StrategyInput
	bars := ConvertKLines(klines)
	closes := quant.ExtractCloses(bars)
	timestamps := quant.ExtractTimestamps(bars)
	lastClose := closes[len(closes)-1]

	input := quant.StrategyInput{
		Closes:     closes,
		Timestamps: timestamps,
		Price:      lastClose,
		Portfolio: quant.PortfolioSnapshot{
			USDTBalance:   portfolio.USDTBalance,
			DeadBTC:       portfolio.DeadBTC,
			FloatBTC:      portfolio.FloatBTC,
			ColdSealedBTC: portfolio.ColdSealedBTC,
		},
		CurrentBarTime: latestOpenTime,
	}

	// 7. Call Step
	output := sigmoid_btc.Step(input, params)

	// 8. Persist RuntimeState
	stateJSON, err := json.Marshal(output.RuntimeState)
	if err != nil {
		return fmt.Errorf("marshal runtime state: %w", err)
	}
	runtimeState.StateJSON = stateJSON
	if err := m.db.WithContext(ctx).Save(&runtimeState).Error; err != nil {
		return fmt.Errorf("save runtime state: %w", err)
	}

	// 9. Process release intents
	if output.ReleaseIntent != nil {
		ri := output.ReleaseIntent
		if ri.IsHard {
			// Update lot types from DEAD_STACK to FLOATING for the specified lots
			if len(ri.LotIDs) > 0 {
				if err := m.db.WithContext(ctx).Model(&store.SpotLot{}).
					Where("id IN ? AND instance_id = ?", ri.LotIDs, inst.ID).
					Update("lot_type", "FLOATING").Error; err != nil {
					logger.Error("failed to update lot types for release", zap.Error(err))
				}
			}

			// Write AuditLog
			payload, _ := json.Marshal(map[string]interface{}{
				"release_amount": ri.Amount,
				"lot_ids":        ri.LotIDs,
				"is_hard":        ri.IsHard,
			})
			audit := store.AuditLog{
				InstanceID: inst.ID,
				UserID:     inst.UserID,
				EventType:  "HARD_RELEASE",
				Payload:    payload,
			}
			if err := m.db.WithContext(ctx).Create(&audit).Error; err != nil {
				logger.Error("failed to write release audit log", zap.Error(err))
			}
		}
	}

	// 10. Translate orders to TradeCommands
	ts := time.Now().UnixMilli()
	var commands []ws.TradeCommand
	var executions []store.SpotExecution

	if output.MacroOrder != nil && output.MacroOrder.BuyAmountUSDT > 0 {
		clientOrderID := fmt.Sprintf("inst%d-MACRO-%d", inst.ID, ts)
		cmd := ws.TradeCommand{
			ClientOrderID: clientOrderID,
			Action:        "BUY",
			Engine:        "MACRO",
			Symbol:        inst.Symbol,
			AmountUSDT:    fmt.Sprintf("%.2f", output.MacroOrder.BuyAmountUSDT),
			LotType:       "DEAD_STACK",
		}
		commands = append(commands, cmd)
		executions = append(executions, store.SpotExecution{
			InstanceID:    inst.ID,
			ClientOrderID: clientOrderID,
			Action:        "BUY",
			Engine:        "MACRO",
			LotType:       "DEAD_STACK",
			Symbol:        inst.Symbol,
			AmountUSDT:    cmd.AmountUSDT,
			Status:        "pending",
		})
	}

	if output.MicroOrder != nil && output.MicroOrder.OrderUSD != 0 {
		clientOrderID := fmt.Sprintf("inst%d-MICRO-%d", inst.ID, ts)
		action := "BUY"
		if output.MicroOrder.OrderUSD < 0 {
			action = "SELL"
		}
		cmd := ws.TradeCommand{
			ClientOrderID: clientOrderID,
			Action:        action,
			Engine:        "MICRO",
			Symbol:        inst.Symbol,
			LotType:       "FLOATING",
		}
		orderAbs := output.MicroOrder.OrderUSD
		if orderAbs < 0 {
			orderAbs = -orderAbs
		}
		if action == "BUY" {
			cmd.AmountUSDT = fmt.Sprintf("%.2f", orderAbs)
		} else {
			// For SELL, convert USD to asset quantity using current price
			if input.Price > 0 {
				cmd.QtyAsset = fmt.Sprintf("%.8f", orderAbs/input.Price)
			}
		}
		commands = append(commands, cmd)

		exec := store.SpotExecution{
			InstanceID:    inst.ID,
			ClientOrderID: clientOrderID,
			Action:        action,
			Engine:        "MICRO",
			LotType:       "FLOATING",
			Symbol:        inst.Symbol,
			Status:        "pending",
		}
		if action == "BUY" {
			exec.AmountUSDT = cmd.AmountUSDT
		} else {
			exec.QtyAsset = cmd.QtyAsset
		}
		executions = append(executions, exec)
	}

	// 11. Create executions and send commands
	for i, exec := range executions {
		if err := m.db.WithContext(ctx).Create(&exec).Error; err != nil {
			logger.Error("failed to create spot execution", zap.Error(err),
				zap.String("client_order_id", exec.ClientOrderID))
			continue
		}

		if err := m.hub.SendToAgent(inst.UserID, commands[i]); err != nil {
			if err == ws.ErrNotConnected {
				// 13. Log warning if agent not connected
				logger.Warn("agent not connected, command queued",
					zap.Uint("user_id", inst.UserID),
					zap.String("client_order_id", commands[i].ClientOrderID))
			} else {
				logger.Error("failed to send command to agent", zap.Error(err),
					zap.String("client_order_id", commands[i].ClientOrderID))
			}
		} else {
			logger.Info("trade command sent",
				zap.String("client_order_id", commands[i].ClientOrderID),
				zap.String("action", commands[i].Action),
				zap.String("engine", commands[i].Engine))
		}
	}

	// 12. Update LastProcessedBarTime
	portfolio.LastProcessedBarTime = latestOpenTime
	if err := m.db.WithContext(ctx).Save(&portfolio).Error; err != nil {
		return fmt.Errorf("update last processed bar time: %w", err)
	}

	return nil
}
