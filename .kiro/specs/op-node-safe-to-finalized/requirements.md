# Requirements Document

## Introduction

This feature modifies the op-node behavior to automatically trigger finalized block status whenever a safe block status is triggered. Currently, op-node handles safe blocks and finalized blocks separately through different L1 polling mechanisms. The requirement is to ensure that when op-node processes a safe block signal, it also immediately processes the same block as finalized, effectively making safe blocks equivalent to finalized blocks in the op-node's block status management.

## Requirements

### Requirement 1

**User Story:** As an op-node operator, I want safe blocks to automatically be treated as finalized blocks, so that the L2 chain achieves faster finality without waiting for separate L1 finalized block signals.

#### Acceptance Criteria

1. WHEN op-node receives an L1 safe block signal THEN the system SHALL also process that block as a finalized block
2. WHEN the `onL1Safe` function is called THEN the system SHALL also call the `onL1Finalized` function with the same block reference
3. WHEN `StatusTracker.OnL1Safe` method is invoked THEN the system SHALL also invoke `StatusTracker.OnL1Finalized` with the same L1 block reference
4. WHEN a safe block is processed THEN the system SHALL update both safe and finalized status in a single operation
5. WHEN logging safe block events THEN the system SHALL also log the corresponding finalized block events

### Requirement 2

**User Story:** As a developer maintaining op-node, I want the safe-to-finalized behavior to be implemented without breaking existing functionality, so that current L1 finalized block polling continues to work as expected.

#### Acceptance Criteria

1. WHEN the existing L1 finalized block polling receives a finalized signal THEN the system SHALL continue to process it normally
2. WHEN both safe and explicit finalized signals are received for the same block THEN the system SHALL handle duplicate finalized processing gracefully
3. WHEN the modification is applied THEN existing L1 safe block polling SHALL continue to function unchanged
4. WHEN the system processes finalized blocks THEN all existing finalizer components SHALL receive the signals as before

### Requirement 3

**User Story:** As an op-node operator, I want the system to maintain proper logging and metrics for both safe and finalized block processing, so that I can monitor the enhanced finality behavior.

#### Acceptance Criteria

1. WHEN a safe block triggers finalized processing THEN the system SHALL log both safe and finalized block events
2. WHEN metrics are recorded for safe blocks THEN the system SHALL also record corresponding finalized block metrics
3. WHEN the enhanced behavior is active THEN existing log formats and metric names SHALL remain unchanged
4. WHEN debugging block processing THEN logs SHALL clearly indicate both safe and finalized status updates