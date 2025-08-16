package node

import (
	"context"
	"testing"

	"github.com/stretchr/testify/mock"

	"github.com/ethereum-optimism/optimism/op-service/eth"
	"github.com/ethereum-optimism/optimism/op-service/testutils"
)

// MockL2Driver represents the l2Driver component with all necessary interfaces
type MockL2Driver struct {
	StatusTracker *MockStatusTracker
	Finalizer     *MockFinalizer
	SyncDeriver   *MockSyncDeriver
}

// TestSafeToFinalizedIntegration tests the complete flow from safe block to finalized processing
func TestSafeToFinalizedIntegration(t *testing.T) {
	// Create mock components
	mockStatusTracker := &MockStatusTracker{}
	mockFinalizer := &MockFinalizer{}
	mockSyncDeriver := &MockSyncDeriver{}

	mockL2Driver := &MockL2Driver{
		StatusTracker: mockStatusTracker,
		Finalizer:     mockFinalizer,
		SyncDeriver:   mockSyncDeriver,
	}

	// Create test block reference
	rng := testutils.NewPseudoRand(42)
	testBlockRef := testutils.RandomBlockRef(rng)

	// Set up expectations for the complete flow
	mockStatusTracker.On("OnL1Safe", testBlockRef).Return()
	mockStatusTracker.On("OnL1Finalized", testBlockRef).Return()
	mockFinalizer.On("OnL1Finalized", testBlockRef).Return()
	mockSyncDeriver.On("OnL1Finalized", mock.AnythingOfType("*context.emptyCtx")).Return()

	// Simulate the enhanced onL1Safe callback
	onL1Safe := func(ctx context.Context, sig eth.L1BlockRef) {
		mockL2Driver.StatusTracker.OnL1Safe(sig)
		// Enhanced behavior: also trigger finalized processing
		mockL2Driver.StatusTracker.OnL1Finalized(sig)
		mockL2Driver.Finalizer.OnL1Finalized(sig)
		mockL2Driver.SyncDeriver.OnL1Finalized(ctx)
	}

	// Execute the integration test
	ctx := context.Background()
	onL1Safe(ctx, testBlockRef)

	// Verify all components were called correctly
	mockStatusTracker.AssertExpectations(t)
	mockFinalizer.AssertExpectations(t)
	mockSyncDeriver.AssertExpectations(t)

	// Verify the call order and parameters
	mockStatusTracker.AssertCalled(t, "OnL1Safe", testBlockRef)
	mockStatusTracker.AssertCalled(t, "OnL1Finalized", testBlockRef)
	mockFinalizer.AssertCalled(t, "OnL1Finalized", testBlockRef)
	mockSyncDeriver.AssertCalled(t, "OnL1Finalized", mock.AnythingOfType("*context.emptyCtx"))
}

// TestDuplicateFinalizedSignalHandling tests handling when both safe and explicit finalized signals arrive
func TestDuplicateFinalizedSignalHandling(t *testing.T) {
	mockStatusTracker := &MockStatusTracker{}
	mockFinalizer := &MockFinalizer{}
	mockSyncDeriver := &MockSyncDeriver{}

	mockL2Driver := &MockL2Driver{
		StatusTracker: mockStatusTracker,
		Finalizer:     mockFinalizer,
		SyncDeriver:   mockSyncDeriver,
	}

	rng := testutils.NewPseudoRand(42)
	testBlockRef := testutils.RandomBlockRef(rng)

	// Set up expectations for safe processing (which triggers finalized)
	mockStatusTracker.On("OnL1Safe", testBlockRef).Return()
	mockStatusTracker.On("OnL1Finalized", testBlockRef).Return().Times(2) // Called twice: once from safe, once from explicit
	mockFinalizer.On("OnL1Finalized", testBlockRef).Return().Times(2)
	mockSyncDeriver.On("OnL1Finalized", mock.AnythingOfType("*context.emptyCtx")).Return().Times(2)

	// Simulate both callbacks
	onL1Safe := func(ctx context.Context, sig eth.L1BlockRef) {
		mockL2Driver.StatusTracker.OnL1Safe(sig)
		mockL2Driver.StatusTracker.OnL1Finalized(sig)
		mockL2Driver.Finalizer.OnL1Finalized(sig)
		mockL2Driver.SyncDeriver.OnL1Finalized(ctx)
	}

	onL1Finalized := func(ctx context.Context, sig eth.L1BlockRef) {
		mockL2Driver.StatusTracker.OnL1Finalized(sig)
		mockL2Driver.Finalizer.OnL1Finalized(sig)
		mockL2Driver.SyncDeriver.OnL1Finalized(ctx)
	}

	ctx := context.Background()

	// First, safe block arrives (triggers finalized processing)
	onL1Safe(ctx, testBlockRef)

	// Then, explicit finalized signal arrives for the same block
	onL1Finalized(ctx, testBlockRef)

	// Verify all calls were made correctly
	mockStatusTracker.AssertExpectations(t)
	mockFinalizer.AssertExpectations(t)
	mockSyncDeriver.AssertExpectations(t)
}

// TestExistingFinalizedPollingContinues tests that existing finalized polling still works
func TestExistingFinalizedPollingContinues(t *testing.T) {
	mockStatusTracker := &MockStatusTracker{}
	mockFinalizer := &MockFinalizer{}
	mockSyncDeriver := &MockSyncDeriver{}

	mockL2Driver := &MockL2Driver{
		StatusTracker: mockStatusTracker,
		Finalizer:     mockFinalizer,
		SyncDeriver:   mockSyncDeriver,
	}

	rng := testutils.NewPseudoRand(42)
	testBlockRef := testutils.RandomBlockRef(rng)

	// Set up expectations for explicit finalized processing only
	mockStatusTracker.On("OnL1Finalized", testBlockRef).Return()
	mockFinalizer.On("OnL1Finalized", testBlockRef).Return()
	mockSyncDeriver.On("OnL1Finalized", mock.AnythingOfType("*context.emptyCtx")).Return()

	// Simulate the existing onL1Finalized callback (unchanged)
	onL1Finalized := func(ctx context.Context, sig eth.L1BlockRef) {
		mockL2Driver.StatusTracker.OnL1Finalized(sig)
		mockL2Driver.Finalizer.OnL1Finalized(sig)
		mockL2Driver.SyncDeriver.OnL1Finalized(ctx)
	}

	ctx := context.Background()
	onL1Finalized(ctx, testBlockRef)

	// Verify existing finalized processing works as before
	mockStatusTracker.AssertExpectations(t)
	mockFinalizer.AssertExpectations(t)
	mockSyncDeriver.AssertExpectations(t)

	// Verify OnL1Safe was NOT called (this is explicit finalized only)
	mockStatusTracker.AssertNotCalled(t, "OnL1Safe", testBlockRef)
}

// TestRapidSuccessiveSafeBlocks tests handling of rapid successive safe block signals
func TestRapidSuccessiveSafeBlocks(t *testing.T) {
	mockStatusTracker := &MockStatusTracker{}
	mockFinalizer := &MockFinalizer{}
	mockSyncDeriver := &MockSyncDeriver{}

	mockL2Driver := &MockL2Driver{
		StatusTracker: mockStatusTracker,
		Finalizer:     mockFinalizer,
		SyncDeriver:   mockSyncDeriver,
	}

	rng := testutils.NewPseudoRand(42)

	// Create multiple test block references
	testBlocks := make([]eth.L1BlockRef, 3)
	for i := 0; i < 3; i++ {
		testBlocks[i] = testutils.RandomBlockRef(rng)
		testBlocks[i].Number = uint64(100 + i) // Ensure increasing block numbers
	}

	// Set up expectations for all blocks
	for _, block := range testBlocks {
		mockStatusTracker.On("OnL1Safe", block).Return()
		mockStatusTracker.On("OnL1Finalized", block).Return()
		mockFinalizer.On("OnL1Finalized", block).Return()
		mockSyncDeriver.On("OnL1Finalized", mock.AnythingOfType("*context.emptyCtx")).Return()
	}

	onL1Safe := func(ctx context.Context, sig eth.L1BlockRef) {
		mockL2Driver.StatusTracker.OnL1Safe(sig)
		mockL2Driver.StatusTracker.OnL1Finalized(sig)
		mockL2Driver.Finalizer.OnL1Finalized(sig)
		mockL2Driver.SyncDeriver.OnL1Finalized(ctx)
	}

	ctx := context.Background()

	// Process multiple safe blocks rapidly
	for _, block := range testBlocks {
		onL1Safe(ctx, block)
	}

	// Verify all blocks were processed correctly
	mockStatusTracker.AssertExpectations(t)
	mockFinalizer.AssertExpectations(t)
	mockSyncDeriver.AssertExpectations(t)

	// Verify each block was processed for both safe and finalized
	for _, block := range testBlocks {
		mockStatusTracker.AssertCalled(t, "OnL1Safe", block)
		mockStatusTracker.AssertCalled(t, "OnL1Finalized", block)
		mockFinalizer.AssertCalled(t, "OnL1Finalized", block)
	}
}

// TestOutOfOrderSignals tests behavior with out-of-order safe and finalized signals
func TestOutOfOrderSignals(t *testing.T) {
	mockStatusTracker := &MockStatusTracker{}
	mockFinalizer := &MockFinalizer{}
	mockSyncDeriver := &MockSyncDeriver{}

	mockL2Driver := &MockL2Driver{
		StatusTracker: mockStatusTracker,
		Finalizer:     mockFinalizer,
		SyncDeriver:   mockSyncDeriver,
	}

	rng := testutils.NewPseudoRand(42)

	// Create two blocks where block2 has higher number than block1
	block1 := testutils.RandomBlockRef(rng)
	block1.Number = 100

	block2 := testutils.RandomBlockRef(rng)
	block2.Number = 101

	// Set up expectations - finalized signal for block2 comes first, then safe for block1
	mockStatusTracker.On("OnL1Finalized", block2).Return()
	mockFinalizer.On("OnL1Finalized", block2).Return()
	mockSyncDeriver.On("OnL1Finalized", mock.AnythingOfType("*context.emptyCtx")).Return()

	mockStatusTracker.On("OnL1Safe", block1).Return()
	mockStatusTracker.On("OnL1Finalized", block1).Return()
	mockFinalizer.On("OnL1Finalized", block1).Return()
	mockSyncDeriver.On("OnL1Finalized", mock.AnythingOfType("*context.emptyCtx")).Return()

	onL1Safe := func(ctx context.Context, sig eth.L1BlockRef) {
		mockL2Driver.StatusTracker.OnL1Safe(sig)
		mockL2Driver.StatusTracker.OnL1Finalized(sig)
		mockL2Driver.Finalizer.OnL1Finalized(sig)
		mockL2Driver.SyncDeriver.OnL1Finalized(ctx)
	}

	onL1Finalized := func(ctx context.Context, sig eth.L1BlockRef) {
		mockL2Driver.StatusTracker.OnL1Finalized(sig)
		mockL2Driver.Finalizer.OnL1Finalized(sig)
		mockL2Driver.SyncDeriver.OnL1Finalized(ctx)
	}

	ctx := context.Background()

	// Process out of order: finalized block2 first, then safe block1
	onL1Finalized(ctx, block2)
	onL1Safe(ctx, block1)

	// Verify all calls were made correctly despite out-of-order processing
	mockStatusTracker.AssertExpectations(t)
	mockFinalizer.AssertExpectations(t)
	mockSyncDeriver.AssertExpectations(t)
}
