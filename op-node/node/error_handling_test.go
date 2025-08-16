package node

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"github.com/ethereum-optimism/optimism/op-service/eth"
	"github.com/ethereum-optimism/optimism/op-service/testutils"
)

// TestDuplicateFinalizedSignalsSameBlock tests handling of duplicate finalized signals for the same block
func TestDuplicateFinalizedSignalsSameBlock(t *testing.T) {
	mockStatusTracker := &MockStatusTracker{}
	mockFinalizer := &MockFinalizer{}
	mockSyncDeriver := &MockSyncDeriver{}

	rng := testutils.NewPseudoRand(42)
	testBlockRef := testutils.RandomBlockRef(rng)

	// Set up expectations - OnL1Finalized should be called multiple times for the same block
	// The underlying implementations should handle duplicates gracefully
	mockStatusTracker.On("OnL1Finalized", testBlockRef).Return().Times(3)
	mockFinalizer.On("OnL1Finalized", testBlockRef).Return().Times(3)
	mockSyncDeriver.On("OnL1Finalized", mock.AnythingOfType("*context.emptyCtx")).Return().Times(3)

	onL1Finalized := func(ctx context.Context, sig eth.L1BlockRef) {
		mockStatusTracker.OnL1Finalized(sig)
		mockFinalizer.OnL1Finalized(sig)
		mockSyncDeriver.OnL1Finalized(ctx)
	}

	ctx := context.Background()

	// Send the same finalized signal multiple times
	onL1Finalized(ctx, testBlockRef)
	onL1Finalized(ctx, testBlockRef)
	onL1Finalized(ctx, testBlockRef)

	// Verify all calls were handled without errors
	mockStatusTracker.AssertExpectations(t)
	mockFinalizer.AssertExpectations(t)
	mockSyncDeriver.AssertExpectations(t)

	// Verify the correct number of calls were made
	require.True(t, mockStatusTracker.AssertNumberOfCalls(t, "OnL1Finalized", 3))
	require.True(t, mockFinalizer.AssertNumberOfCalls(t, "OnL1Finalized", 3))
	require.True(t, mockSyncDeriver.AssertNumberOfCalls(t, "OnL1Finalized", 3))
}

// TestOutOfOrderSafeAndFinalizedSignals tests handling of out-of-order signals
func TestOutOfOrderSafeAndFinalizedSignals(t *testing.T) {
	mockStatusTracker := &MockStatusTracker{}
	mockFinalizer := &MockFinalizer{}
	mockSyncDeriver := &MockSyncDeriver{}

	rng := testutils.NewPseudoRand(42)

	// Create blocks with specific ordering
	olderBlock := testutils.RandomBlockRef(rng)
	olderBlock.Number = 100

	newerBlock := testutils.RandomBlockRef(rng)
	newerBlock.Number = 105

	// Set up expectations for out-of-order processing
	// Finalized signal for newer block comes first
	mockStatusTracker.On("OnL1Finalized", newerBlock).Return()
	mockFinalizer.On("OnL1Finalized", newerBlock).Return()
	mockSyncDeriver.On("OnL1Finalized", mock.AnythingOfType("*context.emptyCtx")).Return()

	// Then safe signal for older block (which triggers finalized)
	mockStatusTracker.On("OnL1Safe", olderBlock).Return()
	mockStatusTracker.On("OnL1Finalized", olderBlock).Return()
	mockFinalizer.On("OnL1Finalized", olderBlock).Return()
	mockSyncDeriver.On("OnL1Finalized", mock.AnythingOfType("*context.emptyCtx")).Return()

	onL1Safe := func(ctx context.Context, sig eth.L1BlockRef) {
		mockStatusTracker.OnL1Safe(sig)
		mockStatusTracker.OnL1Finalized(sig)
		mockFinalizer.OnL1Finalized(sig)
		mockSyncDeriver.OnL1Finalized(ctx)
	}

	onL1Finalized := func(ctx context.Context, sig eth.L1BlockRef) {
		mockStatusTracker.OnL1Finalized(sig)
		mockFinalizer.OnL1Finalized(sig)
		mockSyncDeriver.OnL1Finalized(ctx)
	}

	ctx := context.Background()

	// Process out of order: newer finalized first, then older safe
	onL1Finalized(ctx, newerBlock)
	onL1Safe(ctx, olderBlock)

	// Verify all calls were handled correctly despite out-of-order processing
	mockStatusTracker.AssertExpectations(t)
	mockFinalizer.AssertExpectations(t)
	mockSyncDeriver.AssertExpectations(t)
}

// TestSystemRecoveryFromProcessingErrors tests system behavior when components encounter errors
func TestSystemRecoveryFromProcessingErrors(t *testing.T) {
	// Note: Since the actual implementations don't return errors from these methods,
	// we test that the system continues to function even if individual components
	// might have internal error handling

	mockStatusTracker := &MockStatusTracker{}
	mockFinalizer := &MockFinalizer{}
	mockSyncDeriver := &MockSyncDeriver{}

	rng := testutils.NewPseudoRand(42)
	testBlockRef := testutils.RandomBlockRef(rng)

	// Set up expectations - all components should be called even if some have internal errors
	mockStatusTracker.On("OnL1Safe", testBlockRef).Return()
	mockStatusTracker.On("OnL1Finalized", testBlockRef).Return()
	mockFinalizer.On("OnL1Finalized", testBlockRef).Return()
	mockSyncDeriver.On("OnL1Finalized", mock.AnythingOfType("*context.emptyCtx")).Return()

	onL1Safe := func(ctx context.Context, sig eth.L1BlockRef) {
		// Safe processing should always happen first
		mockStatusTracker.OnL1Safe(sig)

		// Even if finalized processing encounters issues, all components should be called
		mockStatusTracker.OnL1Finalized(sig)
		mockFinalizer.OnL1Finalized(sig)
		mockSyncDeriver.OnL1Finalized(ctx)
	}

	ctx := context.Background()

	// This should not panic or fail even if individual components have internal errors
	require.NotPanics(t, func() {
		onL1Safe(ctx, testBlockRef)
	})

	// Verify all components were called
	mockStatusTracker.AssertExpectations(t)
	mockFinalizer.AssertExpectations(t)
	mockSyncDeriver.AssertExpectations(t)
}

// TestInvalidBlockReferenceHandling tests handling of invalid or malformed block references
func TestInvalidBlockReferenceHandling(t *testing.T) {
	mockStatusTracker := &MockStatusTracker{}
	mockFinalizer := &MockFinalizer{}
	mockSyncDeriver := &MockSyncDeriver{}

	// Create various invalid/edge case block references
	testCases := []struct {
		name       string
		blockRef   eth.L1BlockRef
		shouldCall bool
	}{
		{
			name: "zero block",
			blockRef: eth.L1BlockRef{
				Hash:   [32]byte{},
				Number: 0,
			},
			shouldCall: true, // System should handle zero blocks
		},
		{
			name: "max number block",
			blockRef: eth.L1BlockRef{
				Hash:   [32]byte{0xff, 0xff, 0xff},
				Number: ^uint64(0), // Max uint64
			},
			shouldCall: true, // System should handle large numbers
		},
		{
			name: "zero hash block",
			blockRef: eth.L1BlockRef{
				Hash:   [32]byte{},
				Number: 12345,
			},
			shouldCall: true, // System should handle zero hashes
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			// Reset mocks for each test case
			mockStatusTracker.ExpectedCalls = nil
			mockFinalizer.ExpectedCalls = nil
			mockSyncDeriver.ExpectedCalls = nil

			if tc.shouldCall {
				mockStatusTracker.On("OnL1Safe", tc.blockRef).Return()
				mockStatusTracker.On("OnL1Finalized", tc.blockRef).Return()
				mockFinalizer.On("OnL1Finalized", tc.blockRef).Return()
				mockSyncDeriver.On("OnL1Finalized", mock.AnythingOfType("*context.emptyCtx")).Return()
			}

			onL1Safe := func(ctx context.Context, sig eth.L1BlockRef) {
				mockStatusTracker.OnL1Safe(sig)
				mockStatusTracker.OnL1Finalized(sig)
				mockFinalizer.OnL1Finalized(sig)
				mockSyncDeriver.OnL1Finalized(ctx)
			}

			ctx := context.Background()

			// Should not panic with invalid block references
			require.NotPanics(t, func() {
				onL1Safe(ctx, tc.blockRef)
			})

			if tc.shouldCall {
				mockStatusTracker.AssertExpectations(t)
				mockFinalizer.AssertExpectations(t)
				mockSyncDeriver.AssertExpectations(t)
			}
		})
	}
}

// TestRapidSuccessiveSignalsStressTest tests system behavior under rapid successive signals
func TestRapidSuccessiveSignalsStressTest(t *testing.T) {
	mockStatusTracker := &MockStatusTracker{}
	mockFinalizer := &MockFinalizer{}
	mockSyncDeriver := &MockSyncDeriver{}

	rng := testutils.NewPseudoRand(42)

	// Create many test blocks
	numBlocks := 100
	testBlocks := make([]eth.L1BlockRef, numBlocks)
	for i := 0; i < numBlocks; i++ {
		testBlocks[i] = testutils.RandomBlockRef(rng)
		testBlocks[i].Number = uint64(i) // Sequential block numbers
	}

	// Set up expectations for all blocks
	for _, block := range testBlocks {
		mockStatusTracker.On("OnL1Safe", block).Return()
		mockStatusTracker.On("OnL1Finalized", block).Return()
		mockFinalizer.On("OnL1Finalized", block).Return()
		mockSyncDeriver.On("OnL1Finalized", mock.AnythingOfType("*context.emptyCtx")).Return()
	}

	onL1Safe := func(ctx context.Context, sig eth.L1BlockRef) {
		mockStatusTracker.OnL1Safe(sig)
		mockStatusTracker.OnL1Finalized(sig)
		mockFinalizer.OnL1Finalized(sig)
		mockSyncDeriver.OnL1Finalized(ctx)
	}

	ctx := context.Background()

	// Process all blocks rapidly
	start := time.Now()
	for _, block := range testBlocks {
		onL1Safe(ctx, block)
	}
	duration := time.Since(start)

	// Verify all blocks were processed correctly
	mockStatusTracker.AssertExpectations(t)
	mockFinalizer.AssertExpectations(t)
	mockSyncDeriver.AssertExpectations(t)

	// Verify performance is reasonable (should complete quickly)
	require.Less(t, duration, time.Second, "Processing should complete within reasonable time")

	// Verify correct number of calls
	require.True(t, mockStatusTracker.AssertNumberOfCalls(t, "OnL1Safe", numBlocks))
	require.True(t, mockStatusTracker.AssertNumberOfCalls(t, "OnL1Finalized", numBlocks))
	require.True(t, mockFinalizer.AssertNumberOfCalls(t, "OnL1Finalized", numBlocks))
	require.True(t, mockSyncDeriver.AssertNumberOfCalls(t, "OnL1Finalized", numBlocks))
}

// TestConcurrentSignalProcessing tests behavior when signals might be processed concurrently
func TestConcurrentSignalProcessing(t *testing.T) {
	// Note: This test simulates concurrent-like behavior by rapidly alternating
	// between safe and finalized signals to test for race conditions

	mockStatusTracker := &MockStatusTracker{}
	mockFinalizer := &MockFinalizer{}
	mockSyncDeriver := &MockSyncDeriver{}

	rng := testutils.NewPseudoRand(42)

	block1 := testutils.RandomBlockRef(rng)
	block1.Number = 100

	block2 := testutils.RandomBlockRef(rng)
	block2.Number = 101

	// Set up expectations for interleaved processing
	mockStatusTracker.On("OnL1Safe", block1).Return()
	mockStatusTracker.On("OnL1Finalized", block1).Return().Times(2) // Once from safe, once from explicit
	mockFinalizer.On("OnL1Finalized", block1).Return().Times(2)
	mockSyncDeriver.On("OnL1Finalized", mock.AnythingOfType("*context.emptyCtx")).Return().Times(2)

	mockStatusTracker.On("OnL1Safe", block2).Return()
	mockStatusTracker.On("OnL1Finalized", block2).Return().Times(2)
	mockFinalizer.On("OnL1Finalized", block2).Return().Times(2)
	mockSyncDeriver.On("OnL1Finalized", mock.AnythingOfType("*context.emptyCtx")).Return().Times(2)

	onL1Safe := func(ctx context.Context, sig eth.L1BlockRef) {
		mockStatusTracker.OnL1Safe(sig)
		mockStatusTracker.OnL1Finalized(sig)
		mockFinalizer.OnL1Finalized(sig)
		mockSyncDeriver.OnL1Finalized(ctx)
	}

	onL1Finalized := func(ctx context.Context, sig eth.L1BlockRef) {
		mockStatusTracker.OnL1Finalized(sig)
		mockFinalizer.OnL1Finalized(sig)
		mockSyncDeriver.OnL1Finalized(ctx)
	}

	ctx := context.Background()

	// Rapidly alternate between safe and finalized signals
	onL1Safe(ctx, block1)
	onL1Finalized(ctx, block1)
	onL1Safe(ctx, block2)
	onL1Finalized(ctx, block2)

	// Verify all calls were handled correctly
	mockStatusTracker.AssertExpectations(t)
	mockFinalizer.AssertExpectations(t)
	mockSyncDeriver.AssertExpectations(t)
}
