package status

import (
	"context"
	"testing"

	"github.com/ethereum-optimism/optimism/op-node/rollup"
	"github.com/ethereum-optimism/optimism/op-node/rollup/engine"
	"github.com/ethereum-optimism/optimism/op-service/eth"
	"github.com/ethereum-optimism/optimism/op-service/testlog"
	"github.com/ethereum/go-ethereum/log"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

type NoopMetrics struct{}

func (m NoopMetrics) RecordL1ReorgDepth(d uint64)                 {}
func (m NoopMetrics) RecordL1Ref(name string, ref eth.L1BlockRef) {}

func TestStatus(t *testing.T) {

	tracker := NewStatusTracker(testlog.Logger(t, log.LevelDebug), NoopMetrics{})

	status := tracker.SyncStatus()
	require.Equal(t, eth.SyncStatus{}, *status)

	tracker.OnEvent(context.Background(), engine.ForkchoiceUpdateEvent{
		UnsafeL2Head:    eth.L2BlockRef{Number: 101},
		SafeL2Head:      eth.L2BlockRef{Number: 102},
		FinalizedL2Head: eth.L2BlockRef{Number: 99},
	})
	status = tracker.SyncStatus()

	// this is a general invariant which should hold both pre and post interop
	require.GreaterOrEqual(t, status.LocalSafeL2.Number, status.SafeL2.Number)

	require.Equal(t, status.UnsafeL2.Number, uint64(101))
	require.Equal(t, status.SafeL2.Number, uint64(102))
	require.Equal(t, status.FinalizedL2.Number, uint64(99))

	// If this were to happen while other fields remain nonzero
	// the batcher might try and load blocks from genesis
	// which would cause a major issue:
	require.NotZero(t, status.LocalSafeL2.Number)

	tracker.OnEvent(context.Background(), rollup.ResetEvent{})
	status = tracker.SyncStatus()

	require.Zero(t, status.LocalSafeL2.Number)
	require.Zero(t, status.SafeL2.Number)
	require.Zero(t, status.UnsafeL2.Number)
	require.Zero(t, status.CurrentL1.Number)
}

// TestOnL1SafeTriggersFinalized tests that OnL1Safe also triggers OnL1Finalized
func TestOnL1SafeTriggersFinalized(t *testing.T) {
	logger := testlog.Logger(t, log.LevelDebug)

	// Create a mock metrics that can track calls
	mockMetrics := &MockMetrics{}

	tracker := NewStatusTracker(logger, mockMetrics)

	// Create test L1 block reference
	testL1Block := eth.L1BlockRef{
		Hash:   [32]byte{0x01, 0x02, 0x03},
		Number: 100,
	}

	// Set up expectations for metrics calls
	mockMetrics.On("RecordL1Ref", "l1_safe", testL1Block).Return()
	mockMetrics.On("RecordL1Ref", "l1_finalized", testL1Block).Return()

	// Call OnL1Safe
	tracker.OnL1Safe(testL1Block)

	// Verify that both safe and finalized status are updated
	status := tracker.SyncStatus()
	require.Equal(t, testL1Block, status.SafeL1)
	require.Equal(t, testL1Block, status.FinalizedL1)
	require.Equal(t, testL1Block, status.CurrentL1Finalized)

	// Verify metrics were called for both safe and finalized
	mockMetrics.AssertExpectations(t)
}

// TestOnL1SafeLogging tests that proper logging occurs for both safe and finalized events
func TestOnL1SafeLogging(t *testing.T) {
	// Create a test logger that captures log entries
	logger, logs := testlog.LoggerWithRecorder(t, log.LevelInfo)

	tracker := NewStatusTracker(logger, NoopMetrics{})

	testL1Block := eth.L1BlockRef{
		Hash:   [32]byte{0x01, 0x02, 0x03},
		Number: 100,
	}

	// Call OnL1Safe
	tracker.OnL1Safe(testL1Block)

	// Verify that both safe and finalized log entries were created
	require.GreaterOrEqual(t, len(logs.All()), 2)

	// Check for safe block log
	foundSafeLog := false
	foundFinalizedLog := false

	for _, logEntry := range logs.All() {
		if logEntry.Message == "New L1 safe block" {
			foundSafeLog = true
		}
		if logEntry.Message == "New L1 finalized block" {
			foundFinalizedLog = true
		}
	}

	require.True(t, foundSafeLog, "Expected to find safe block log entry")
	require.True(t, foundFinalizedLog, "Expected to find finalized block log entry")
}

// TestOnL1SafeUpdateSyncStatus tests that UpdateSyncStatus is called appropriately
func TestOnL1SafeUpdateSyncStatus(t *testing.T) {
	tracker := NewStatusTracker(testlog.Logger(t, log.LevelDebug), NoopMetrics{})

	testL1Block := eth.L1BlockRef{
		Hash:   [32]byte{0x01, 0x02, 0x03},
		Number: 100,
	}

	// Get initial status
	initialStatus := tracker.SyncStatus()

	// Call OnL1Safe
	tracker.OnL1Safe(testL1Block)

	// Get updated status
	updatedStatus := tracker.SyncStatus()

	// Verify that status was updated (should be different from initial)
	require.NotEqual(t, initialStatus, updatedStatus)
	require.Equal(t, testL1Block, updatedStatus.SafeL1)
	require.Equal(t, testL1Block, updatedStatus.FinalizedL1)
}

// TestOnL1SafeIdempotent tests that calling OnL1Safe multiple times with same block is safe
func TestOnL1SafeIdempotent(t *testing.T) {
	tracker := NewStatusTracker(testlog.Logger(t, log.LevelDebug), NoopMetrics{})

	testL1Block := eth.L1BlockRef{
		Hash:   [32]byte{0x01, 0x02, 0x03},
		Number: 100,
	}

	// Call OnL1Safe multiple times
	tracker.OnL1Safe(testL1Block)
	firstStatus := tracker.SyncStatus()

	tracker.OnL1Safe(testL1Block)
	secondStatus := tracker.SyncStatus()

	// Status should be the same after multiple calls with same block
	require.Equal(t, firstStatus, secondStatus)
	require.Equal(t, testL1Block, secondStatus.SafeL1)
	require.Equal(t, testL1Block, secondStatus.FinalizedL1)
}

// MockMetrics is a mock implementation for testing metrics calls
type MockMetrics struct {
	mock.Mock
}

func (m *MockMetrics) RecordL1ReorgDepth(d uint64) {
	m.Called(d)
}

func (m *MockMetrics) RecordL1Ref(name string, ref eth.L1BlockRef) {
	m.Called(name, ref)
}
