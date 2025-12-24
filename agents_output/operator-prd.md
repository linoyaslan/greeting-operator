# Operator Product Requirements Document

## Metadata
- **Operator Name**: greeting-operator
- **Created**: 2025-12-24
- **Last Updated**: 2025-12-24

## Problem Statement

The greeting-operator simplifies the creation and management of greeting message ConfigMaps in Kubernetes. Instead of manually creating and updating ConfigMaps with greeting messages, users can declaratively define Greeting resources, and the operator automatically handles all ConfigMap lifecycle management.

This serves primarily as a simple reference implementation for testing operator development workflows. Currently, users must manually write ConfigMap YAML files, apply them, track their state, update them when greetings change, and clean them up when no longer needed. The greeting-operator automates this entire workflow, allowing users to simply create, update, or delete Greeting resources while the operator manages all underlying ConfigMaps.

## Operator Overview

### Purpose
The greeting-operator manages personalized greeting messages stored in Kubernetes ConfigMaps. Each Greeting custom resource represents a single greeting message, and the operator automatically creates, updates, and deletes the corresponding ConfigMaps throughout their lifecycle. This operator provides a minimal, straightforward implementation suitable for testing operator development patterns and workflows.

## Custom Resources

### Greeting

#### Description
One Greeting CR represents a single personalized greeting message that will be stored in a dedicated ConfigMap. Each Greeting creates and manages its own ConfigMap containing the formatted greeting message.

#### Lifecycle
1. **Created**: When a Greeting CR is created, the operator creates a new ConfigMap named "{greeting-name}-configmap" in the same namespace, populates it with a data field "greeting" containing the formatted message "{message}, {recipientName}!", sets the owner reference on the ConfigMap to point to the Greeting CR for automatic cleanup, and updates the Greeting's status with the ConfigMap name, current timestamp, and sets ready to true.

2. **Ready**: A Greeting CR is considered ready when its corresponding ConfigMap has been successfully created and contains the correct greeting message. The ready state (status.ready = true) indicates that the ConfigMap exists and is up-to-date with the Greeting's spec fields.

3. **Updated**: When a Greeting CR is updated (e.g., recipientName or message changes), the operator updates the existing ConfigMap with the new greeting message based on the updated spec fields, updates the status.lastUpdated timestamp to reflect the change, keeps status.ready as true (assuming the update was successful), and recreates the ConfigMap if it doesn't exist for some reason.

4. **Deleted**: When a Greeting CR is deleted, the corresponding ConfigMap is automatically deleted through Kubernetes garbage collection because the operator sets an owner reference on the ConfigMap pointing to the Greeting CR during creation. No additional cleanup logic is needed beyond setting the owner reference.

## CR Relationships

No relationships between CRs. Only one CR kind (Greeting) exists. This is intentionally minimal for testing purposes.

## Operator Responsibilities (High-Level)

### Responsibility 1: ConfigMap Lifecycle Management

**Triggers**:
- Greeting CR events: creation, updates (spec changes), and deletion
- ConfigMap events: deletion or modification of ConfigMaps owned by Greeting CRs

**Outcomes**:

1. **When a Greeting CR is created**: A new ConfigMap exists with the name "{greeting-name}-configmap", containing the formatted greeting message. The Greeting's status reflects the ConfigMap name, timestamp, and ready=true.

2. **When a Greeting CR is updated (spec changes)**: The existing ConfigMap is updated with the new greeting message reflecting the changed spec fields. The status.lastUpdated timestamp is updated to the current time.

3. **When a Greeting CR is deleted**: The associated ConfigMap is automatically removed via owner reference garbage collection. No orphaned ConfigMaps remain.

4. **When a ConfigMap owned by a Greeting is deleted or modified externally**: The operator detects this change and recreates/restores the ConfigMap to match the Greeting CR's spec, ensuring the desired state is maintained (self-healing).

The operator watches Greeting CRs and their owned ConfigMaps, ensuring that the ConfigMaps always reflect the current state of their corresponding Greeting resources. This includes automatic self-healing when ConfigMaps are manually deleted or modified outside of the operator's control.

## Success Criteria

**How users know the operator works correctly**:
- Greeting CR reaches Ready state with status.ready=true
- ConfigMap is successfully created with name "{greeting-name}-configmap"
- ConfigMap contains the correct greeting message in the data.greeting field
- Status fields are populated correctly: configMapName and lastUpdated timestamp
- Updates to recipientName or message in Greeting spec propagate to ConfigMap
- Self-healing works: manually deleted ConfigMaps are recreated automatically by the operator

## User Workflows

### Workflow 1: Create a Greeting

1. User creates a Greeting CR YAML file with desired recipientName and optional message
2. User applies the YAML: `kubectl apply -f greeting.yaml`
3. Expected outcome: Greeting CR is created, operator generates ConfigMap, CR reaches Ready state (status.ready=true)

### Workflow 2: View Greeting Status

1. User runs `kubectl get greeting {name} -o yaml`
2. Expected outcome: User sees the status fields including ready state, ConfigMap name, and lastUpdated timestamp

### Workflow 3: View Greeting Content

1. User runs `kubectl get configmap {greeting-name}-configmap -o yaml`
2. Expected outcome: User sees the actual greeting message in the ConfigMap's data.greeting field

### Workflow 4: Update Greeting Message

1. User edits the Greeting CR to change recipientName or message
2. User applies the change: `kubectl apply -f greeting.yaml`
3. Expected outcome: Operator updates the ConfigMap with new greeting message, updates lastUpdated timestamp

### Workflow 5: List All Greetings

1. User runs `kubectl get greetings`
2. Expected outcome: User sees all Greeting CRs in the namespace

### Workflow 6: Delete a Greeting

1. User runs `kubectl delete greeting {name}`
2. Expected outcome: Greeting CR is deleted, ConfigMap is automatically cleaned up via owner reference garbage collection

## Deployment

**Deployment Method**: Raw Kubernetes manifests with `make deploy` (default operator-sdk approach using Kustomize under the hood)

**Installation Steps**:
1. `make install` - installs the CRDs to the cluster
2. `make deploy` - deploys the operator controller to the cluster
3. `make run` - (alternative) runs the controller locally for development/testing

**Rationale**: Simplest approach built into operator-sdk by default, suitable for minimal testing operator.

## Open Questions

No open questions identified during the interview.
