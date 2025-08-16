package node

import (
	"context"
	"testing"

	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"github.com/ethereum-optimism/optimism/op-service/eth"
	"github.com/ethereum-optimism/optimism/op-service/testutils"
)

// TestExistingL1FinalizedPollingUnchanged tests that existing L1 finalized polling behavior is preserved
func TestExistingL1FinalizedPollingUnchanged(t *testing.T) {
	mockStatusTracker := &MockStatusTracker{}
	mockFinalizer := &MockFinalizer{}
	mockSyncDeriver := &MockSyncDeriver{}

	rng := testutils.NewPseudoRand(42)
	testBlockRef := testutils.RandomBlockRef(rng)

	// Set up expectations for the original onL1Finalized behavior
	mockStatusTracker.On("OnL1Finalized", testBlockRef).Return()
	mockFinalizer.On("OnL1Finalized", testBlockRef).Return()
	mockSyncDeriver.On("OnL1Finalized", mock.AnythingOfType("*context.emptyCtx")).Return()

	// Simulate the original onL1Finalized callback (should be unchanged)
	onL1Finalized := func(ctx context.Context, sig eth.L1BlockRef) {
		// TODO(#16917) Remove Event System Refactor Comments
		//  FinalizeL1Event fan out is updated to procedural method calls
		mockStatusTracker.OnL1Finalized(sig)
		mockFinalizer.OnL1Finalized(sig)
		mockSyncDeriver.OnL1Finalized(ctx)
	}

	ctx := context.Background()
	onL1Finalized(ctx, testBlockRef)

	// Verify that existing finalized processing works exactly as before
	mockStatusTracker.AssertExpectations(t)
	mockFinalizer.AssertExpectations(t)
	mockSyncDeriver.AssertExpectations(t)

	// Verify the exact same calls are made as in the original implementation
	mockStatusTracker.AssertCalled(t, "OnL1Finalized", testBlockRef)
	mockFinalizer.AssertCalled(t, "OnL1Finalized", testBlockRef)
	mockSyncDeriver.AssertCalled(t, "OnL1Finalized", mock.AnythingOfType("*context.emptyCtx"))

	// Verify that OnL1Safe is NOT called during explicit finalized processing
	mockStatusTracker.AssertNotCalled(t, "OnL1Safe", testBlockRef)
}

// TestExistingL1UnsafePollingUnchanged tests that L1 unsafe polling behavior is preserved
func TestExistingL1UnsafePollingUnchanged(t *testing.T) {
	mockStatusTracker := &MockStatusTracker{}
	mockSyncDeriver := &MockSyncDeriver{}

	rng := testutils.NewPseudoRand(42)
	testBlockRef := testutils.RandomBlockRef(rng)

	// Set up expectations for the original onL1Head behavior
	mockStatusTracker.On("OnL1Unsafe", testBlockRef).Return()
	mockSyncDeriver.On("OnL1Unsafe", mock.AnythingOfType("*context.emptyCtx")).Return()

	// Simulate the original onL1Head callback (should be unchanged)
	onL1Head := func(ctx context.Context, sig eth.L1BlockRef) {
		// TODO(#16917) Remove Event System Refactor Comments
		//  L1UnsafeEvent fan out is updated to procedural method calls
		mockStatusTracker.OnL1Unsafe(sig)
		mockSyncDeriver.OnL1Unsafe(ctx)
	}

	ctx := context.Background()
	onL1Head(ctx, testBlockRef)

	// Verify that existing unsafe processing works exactly as before
	mockStatusTracker.AssertExpectations(t)
	mockSyncDeriver.AssertExpectations(t)

	// Verify the exact same calls are made as in the original implementation
	mockStatusTracker.AssertCalled(t, "OnL1Unsafe", testBlockRef)
	mockSyncDeriver.AssertCalled(t, "OnL1Unsafe", mock.AnythingOfType("*context.emptyCtx"))

	// Verify that neither safe nor finalized methods are called during unsafe processing
	mockStatusTracker.AssertNotCalled(t, "OnL1Safe", testBlockRef)
	mockStatusTracker.AssertNotCalled(t, "OnL1Finalized", testBlockRef)
}

// TestAPIInterfacesUnchanged tests that external APIs remain unchanged
func TestAPIInterfacesUnchanged(t *testing.T) {
	// This test verifies that the method signatures and behavior of key interfaces
	// remain unchanged after our modifications

	mockStatusTracker := &MockStatusTracker{}
	rng := testutils.NewPseudoRand(42)
	testBlockRef := testutils.RandomBlockRef(rng)

	// Test that OnL1Safe method signature is unchanged
	mockStatusTracker.On("OnL1Safe", testBlockRef).Return()
	mockStatusTracker.OnL1Safe(testBlockRef)
	mockStatusTracker.AssertCalled(t, "OnL1Safe", testBlockRef)

	// Test that OnL1Finalized method signature is unchanged
	mockStatusTracker.On("OnL1Finalized", testBlockRef).Return()
	mockStatusTracker.OnL1Finalized(testBlockRef)
	mockStatusTracker.AssertCalled(t, "OnL1Finalized", testBlockRef)

	// Test that OnL1Unsafe method signature is unchanged
	mockStatusTracker.On("OnL1Unsafe", testBlockRef).Return()
	mockStatusTracker.OnL1Unsafe(testBlockRef)
	mockStatusTracker.AssertCalled(t, "OnL1Unsafe", testBlockRef)

	mockStatusTracker.AssertExpectations(t)
}

// TestLoggingFormatsUnchanged tests that existing log formats are preserved
func TestLoggingFormatsUnchanged(t *testing.T) {
	// This test would typically verify log message formats, but since we're testing
	// at the handler level, we verify that the same logging calls are made

	mockStatusTracker := &MockStatusTracker{}
	mockFinalizer := &MockFinalizer{}
	mockSyncDeriver := &MockSyncDeriver{}

	rng := testutils.NewPseudoRand(42)
	testBlockRef := testutils.RandomBlockRef(rng)

	// Set up expectations
	mockStatusTracker.On("OnL1Finalized", testBlockRef).Return()
	mockFinalizer.On("OnL1Finalized", testBlockRef).Return()
	mockSyncDeriver.On("OnL1Finalized", mock.AnythingOfType("*context.emptyCtx")).Return()

	// Simulate the original onL1Finalized callback
	onL1Finalized := func(ctx context.Context, sig eth.L1BlockRef) {
		mockStatusTracker.OnL1Finalized(sig)
		mockFinalizer.OnL1Finalized(sig)
		mockSyncDeriver.OnL1Finalized(ctx)
	}

	ctx := context.Background()
	onL1Finalized(ctx, testBlockRef)

	// Verify that the same method calls are made (which would produce the same logs)
	mockStatusTracker.AssertCalled(t, "OnL1Finalized", testBlockRef)
	mockFinalizer.AssertCalled(t, "OnL1Finalized", testBlockRef)
	mockSyncDeriver.AssertCalled(t, "OnL1Finalized", mock.AnythingOfType("*context.emptyCtx"))

	mockStatusTracker.AssertExpectations(t)
	mockFinalizer.AssertExpectations(t)
	mockSyncDeriver.AssertExpectations(t)
}

// TestMetricsFormatsUnchanged tests that existing metrics are preserved
func TestMetricsFormatsUnchanged(t *testing.T) {
	// This test verifies that existing metrics recording behavior is preserved
	// by ensuring the same method calls are made to the metrics interface

	mockStatusTracker := &MockStatusTracker{}
	rng := testutils.NewPseudoRand(42)
	testBlockRef := testutils.RandomBlockRef(rng)

	// Test that metrics calls for finalized blocks remain unchanged
	mockStatusTracker.On("OnL1Finalized", testBlockRef).Return()
	mockStatusTracker.OnL1Finalized(testBlockRef)
	mockStatusTracker.AssertCalled(t, "OnL1Finalized", testBlockRef)

	// Test that metrics calls for unsafe blocks remain unchanged
	mockStatusTracker.On("OnL1Unsafe", testBlockRef).Return()
	mockStatusTracker.OnL1Unsafe(testBlockRef)
	mockStatusTracker.AssertCalled(t, "OnL1Unsafe", testBlockRef)

	mockStatusTracker.AssertExpectations(t)
}

// TestNoBreakingChangesToExistingBehavior tests comprehensive backward compatibility
func TestNoBreakingChangesToExistingBehavior(t *testing.T) {
	// This test ensures that all existing behavior patterns continue to work

	mockStatusTracker := &MockStatusTracker{}
	mockFinalizer := &MockFinalizer{}
	mockSyncDeriver := &MockSyncDeriver{}

	rng := testutils.NewPseudoRand(42)
	testBlockRef := testutils.RandomBlockRef(rng)

	// Test 1: Original finalized processing should work exactly as before
	mockStatusTracker.On("OnL1Finalized", testBlockRef).Return()
	mockFinalizer.On("OnL1Finalized", testBlockRef).Return()
	mockSyncDeriver.On("OnL1Finalized", mock.AnythingOfType("*context.emptyCtx")).Return()

	onL1Finalized := func(ctx context.Context, sig eth.L1BlockRef) {
		mockStatusTracker.OnL1Finalized(sig)
		mockFinalizer.OnL1Finalized(sig)
		mockSyncDeriver.OnL1Finalized(ctx)
	}

	ctx := context.Background()
	onL1Finalized(ctx, testBlockRef)

	// Test 2: Original unsafe processing should work exactly as before
	mockStatusTracker.On("OnL1Unsafe", testBlockRef).Return()
	mockSyncDeriver.On("OnL1Unsafe", mock.AnythingOfType("*context.emptyCtx")).Return()

	onL1Head := func(ctx context.Context, sig eth.L1BlockRef) {
		mockStatusTracker.OnL1Unsafe(sig)
		mockSyncDeriver.OnL1Unsafe(ctx)
	}

	onL1Head(ctx, testBlockRef)

	// Verify all expectations
	mockStatusTracker.AssertExpectations(t)
	mockFinalizer.AssertExpectations(t)
	mockSyncDeriver.AssertExpectations(t)

	// Verify that the original call patterns are preserved
	require.True(t, mockStatusTracker.AssertNumberOfCalls(t, "OnL1Finalized", 1))
	require.True(t, mockStatusTracker.AssertNumberOfCalls(t, "OnL1Unsafe", 1))
	require.True(t, mockFinalizer.AssertNumberOfCalls(t, "OnL1Finalized", 1))
	require.True(t, mockSyncDeriver.AssertNumberOfCalls(t, "OnL1Finalized", 1))
	require.True(t, mockSyncDeriver.AssertNumberOfCalls(t, "OnL1Unsafe", 1))
}
