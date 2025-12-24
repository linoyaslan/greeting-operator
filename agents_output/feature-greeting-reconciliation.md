# Feature Technical Specification: Greeting Reconciliation

## Metadata
- **Feature**: Greeting Reconciliation
- **Operator**: Greeting Operator
- **Version**: v1alpha1
- **Created**: 2025-12-24
- **Status**: Ready for Implementation

## Overview

### Purpose
This feature implements the core reconciliation logic for the Greeting operator. It watches Greeting custom resources and ensures corresponding ConfigMaps exist with properly formatted greeting messages. When a Greeting CR is created or updated, the operator creates or updates a ConfigMap containing the formatted greeting text and updates the Greeting's status fields.

### Scope
**In Scope:**
- Event-driven reconciliation of Greeting CRs (create, update, delete)
- ConfigMap creation with formatted greeting messages
- ConfigMap updates when Greeting spec fields change
- Self-healing by recreating deleted or modified ConfigMaps
- Status field updates (configMapName, lastUpdated, ready)
- Owner references for automatic garbage collection

**Out of Scope:**
- Multiple ConfigMaps per Greeting (each Greeting manages exactly ONE ConfigMap)
- Cross-namespace operations (ConfigMap created in same namespace as Greeting only)
- ConfigMap usage monitoring or tracking
- Complex message templating (only simple string concatenation)
- Validation beyond CRD schema constraints
- Multi-language support or internationalization
- Audit logging (use standard Kubernetes audit logging if needed)
- ConfigMap content beyond the greeting message

### Trigger
**Event-driven reconciliation:**
1. **Greeting CR changes** (create, update, delete) - Primary trigger
2. **ConfigMap changes** (modification or deletion of ConfigMaps owned by Greeting CRs) - For self-healing

Reconciliation runs immediately on any of these events. No periodic reconciliation is configured.

### Prerequisites
1. **CRD Registration**: Greeting CRD (`greetings.greeting.example.com`) must be installed via `make install`
2. **RBAC Permissions**: Operator service account needs:
   - Full CRUD on Greeting resources (get, list, watch, create, update, patch, delete)
   - Full CRUD on ConfigMaps (get, list, watch, create, update, patch, delete)
   - Permission to update Greeting status subresource
3. **Namespace exists**: Target namespace must exist (standard Kubernetes requirement)

No other operators, external resources, or special initialization required. This is a standalone operator with minimal dependencies.

## CR Fields Used/Modified by This Feature

### Target CR
- **Kind**: `Greeting`
- **Group**: `greeting`
- **Domain**: `example.com`
- **Version**: `v1alpha1`
- **Full API Group**: `greeting.example.com`
- **Full API**: `greeting.example.com/v1alpha1`

### Spec Fields Read
This feature reads the following spec fields from the Greeting CR:

| Field | Type | Purpose in This Feature |
|-------|------|-------------------------|
| `recipientName` | string (required) | Used in greeting construction: "{message}, {recipientName}!" |
| `message` | string (optional, default "Hello") | Used in greeting construction. Uses default "Hello" if not provided. |

**Greeting Construction Formula:**
```
ConfigMap data.greeting = "{message}, {recipientName}!"
```

### Status Fields Added by This Feature

This feature does NOT add new status fields. It uses the three existing status fields defined in the Greeting CR specification:

### Status Fields Modified by This Feature

This feature updates the following existing status fields:

| Field | Type | How Modified | When |
|-------|------|--------------|------|
| `configMapName` | string | Set to the name of the created ConfigMap (`{greeting-name}-configmap`) | When ConfigMap is created |
| `lastUpdated` | string | Set to current timestamp in RFC3339 format | When ConfigMap is created or updated |
| `ready` | bool | Set to `true` when ConfigMap successfully created/updated | After successful ConfigMap operation |

**Status Update Strategy:**
- **ConfigMap created** (didn't exist): Update all status fields (`configMapName`, `lastUpdated`, `ready: true`)
- **ConfigMap updated** (content changed): Update `lastUpdated` to current timestamp, ensure `ready: true`
- **ConfigMap unchanged** (already matches desired state): Skip status update entirely (no API call) - idempotent behavior

### Conditions Added/Modified by This Feature

**NONE.** This feature does not use status conditions. It uses only the simple `ready` boolean field:
- `ready: true` = ConfigMap exists and is up-to-date
- `ready: false` = reconciliation in progress or failed

This keeps the operator simple and avoids unnecessary complexity for a testing/demo operator.

## Reconciliation Logic

### State Detection

**Desired State Source:**
- Greeting CR spec fields: `recipientName` and `message` (or default "Hello")
- ConfigMap should contain: `data.greeting = "{message}, {recipientName}!"`
- ConfigMap should be named: `{greeting-name}-configmap`
- ConfigMap should have owner reference pointing to the Greeting CR

**Actual State Source:**
- Query Kubernetes API for ConfigMap named `{greeting-name}-configmap` in the same namespace
- Compare existing ConfigMap's `data.greeting` value with desired greeting message

### Reconciliation Flow

```
1. Get the Greeting CR
   ↓
2. Calculate desired state
   ↓
3. Check if ConfigMap exists
   ↓
4. ConfigMap exists? → Compare and update if needed
   ConfigMap missing? → Create ConfigMap
   ↓
5. Update Greeting status (if ConfigMap was created/updated)
   ↓
6. Return success
```

### Detailed Steps

#### Step 1: Get the Greeting CR
**Action:** Retrieve the current Greeting resource being reconciled from the API server.

**Idempotency:** Read-only operation, naturally idempotent.

**Error Handling:**
- If Greeting not found (NotFound error): Return nil (resource was deleted, no action needed)
- Other errors: Log error and return error to trigger requeue

**Requeue:** On error, return error for automatic exponential backoff requeue.

```go
// Pseudocode outline
func Step1_GetGreeting(ctx context.Context, req reconcile.Request) (*greetingv1alpha1.Greeting, error) {
    greeting := &greetingv1alpha1.Greeting{}
    err := r.Get(ctx, req.NamespacedName, greeting)
    if err != nil {
        if apierrors.IsNotFound(err) {
            // Greeting was deleted, nothing to do
            return nil, nil
        }
        // Error retrieving Greeting
        log.Error(err, "Failed to get Greeting")
        return nil, err
    }
    return greeting, nil
}
```

#### Step 2: Calculate Desired State
**Action:** Determine what the ConfigMap should look like based on the Greeting spec.

**Calculations:**
- ConfigMap name: `{greeting.Name}-configmap`
- Greeting message: `"{greeting.Spec.Message}, {greeting.Spec.RecipientName}!"`
- Note: If `greeting.Spec.Message` is empty, the CRD default "Hello" is used

**Idempotency:** Pure calculation, no side effects, naturally idempotent.

**Error Handling:** No errors possible (simple string operations).

**Requeue:** No requeue needed.

```go
// Pseudocode outline
func Step2_CalculateDesiredState(greeting *greetingv1alpha1.Greeting) (configMapName string, greetingText string) {
    configMapName = greeting.Name + "-configmap"

    message := greeting.Spec.Message
    if message == "" {
        message = "Hello" // Default value from CRD
    }

    greetingText = fmt.Sprintf("%s, %s!", message, greeting.Spec.RecipientName)

    return configMapName, greetingText
}
```

#### Step 3: Check if ConfigMap Exists
**Action:** Query the API server to determine if the ConfigMap already exists.

**Idempotency:** Read-only operation, naturally idempotent.

**Error Handling:**
- NotFound error: ConfigMap doesn't exist (proceed to Step 5 - Create)
- Other errors: Log error and return error to trigger requeue

**Requeue:** On error, return error for automatic requeue.

```go
// Pseudocode outline
func Step3_GetConfigMap(ctx context.Context, namespace, name string) (*corev1.ConfigMap, bool, error) {
    configMap := &corev1.ConfigMap{}
    err := r.Get(ctx, client.ObjectKey{Namespace: namespace, Name: name}, configMap)
    if err != nil {
        if apierrors.IsNotFound(err) {
            // ConfigMap doesn't exist
            return nil, false, nil
        }
        // Error retrieving ConfigMap
        log.Error(err, "Failed to get ConfigMap", "name", name, "namespace", namespace)
        return nil, false, err
    }
    // ConfigMap exists
    return configMap, true, nil
}
```

#### Step 4: Update ConfigMap (if exists and content differs)
**Action:** If ConfigMap exists, compare its `data.greeting` value with desired greeting message. Update only if different.

**Idempotency:**
- Compare before updating: only update if content differs
- If content matches, skip update (no API call)
- This ensures multiple reconciliations don't cause unnecessary updates

**Error Handling:**
- Update conflict: Log error, return error to trigger requeue (next reconcile will get fresh state)
- Other errors: Log error and return error to trigger requeue

**Requeue:** On error, return error for automatic requeue.

```go
// Pseudocode outline
func Step4_UpdateConfigMap(ctx context.Context, configMap *corev1.ConfigMap, desiredGreeting string) (updated bool, error) {
    currentGreeting := configMap.Data["greeting"]

    if currentGreeting == desiredGreeting {
        // Already in desired state, no update needed
        log.V(1).Info("ConfigMap already matches desired state", "name", configMap.Name)
        return false, nil
    }

    // Update needed
    configMap.Data["greeting"] = desiredGreeting

    err := r.Update(ctx, configMap)
    if err != nil {
        log.Error(err, "Failed to update ConfigMap", "name", configMap.Name)
        return false, err
    }

    log.Info("Updated ConfigMap", "name", configMap.Name, "greeting", desiredGreeting)
    return true, nil
}
```

#### Step 5: Create ConfigMap (if doesn't exist)
**Action:** Create a new ConfigMap with the desired greeting message, owner reference, and labels.

**Idempotency:**
- If ConfigMap already exists (due to race condition), Create will fail with AlreadyExists error
- On next reconciliation, will detect existing ConfigMap and update instead
- This handles race conditions gracefully

**Error Handling:**
- AlreadyExists error: Log info, continue (will be handled on next reconcile)
- RBAC/quota errors: Log error, return error to trigger requeue
- Other errors: Log error and return error to trigger requeue

**Requeue:** On error, return error for automatic requeue.

```go
// Pseudocode outline
func Step5_CreateConfigMap(ctx context.Context, greeting *greetingv1alpha1.Greeting, name, greetingText string) error {
    configMap := &corev1.ConfigMap{
        ObjectMeta: metav1.ObjectMeta{
            Name:      name,
            Namespace: greeting.Namespace,
            Labels: map[string]string{
                "app.kubernetes.io/managed-by":       "greeting-operator",
                "greeting.example.com/greeting-name": greeting.Name,
            },
            OwnerReferences: []metav1.OwnerReference{
                *metav1.NewControllerRef(greeting, greetingv1alpha1.GroupVersion.WithKind("Greeting")),
            },
        },
        Data: map[string]string{
            "greeting": greetingText,
        },
    }

    err := r.Create(ctx, configMap)
    if err != nil {
        if apierrors.IsAlreadyExists(err) {
            // Race condition: ConfigMap was created between check and create
            log.V(1).Info("ConfigMap already exists (race condition)", "name", name)
            return nil // Will be reconciled on next trigger
        }
        log.Error(err, "Failed to create ConfigMap", "name", name)
        return err
    }

    log.Info("Created ConfigMap", "name", name, "greeting", greetingText)
    return nil
}
```

#### Step 6: Update Greeting Status
**Action:** Update the Greeting CR's status subresource with ConfigMap name, timestamp, and ready state.

**Idempotency Strategy:**
- Only update status if ConfigMap was created or updated (Step 4 or Step 5 succeeded)
- If ConfigMap was unchanged (Step 4 returned `updated=false`), skip status update
- This avoids unnecessary status updates when nothing changed

**Error Handling:**
- Update conflict: Log error, return error to trigger requeue (next reconcile will get fresh CR)
- Other errors: Log error and return error to trigger requeue
- Status update failures are not critical - operator will update on next reconciliation

**Requeue:** On error, return error for automatic requeue.

```go
// Pseudocode outline
func Step6_UpdateStatus(ctx context.Context, greeting *greetingv1alpha1.Greeting, configMapName string) error {
    greeting.Status.ConfigMapName = configMapName
    greeting.Status.LastUpdated = metav1.Now().Format(time.RFC3339)
    greeting.Status.Ready = true

    err := r.Status().Update(ctx, greeting)
    if err != nil {
        log.Error(err, "Failed to update Greeting status", "name", greeting.Name)
        return err
    }

    log.Info("Updated Greeting status", "name", greeting.Name, "ready", true)
    return nil
}
```

#### Step 7: Return Success
**Action:** Return `reconcile.Result{}` with no error to indicate successful reconciliation.

**Requeue:** No requeue scheduled. Controller will reconcile again when:
- Greeting CR changes
- ConfigMap owned by this Greeting changes
- ConfigMap is deleted (self-healing trigger)

```go
// Pseudocode outline
func Step7_ReturnSuccess() (reconcile.Result, error) {
    return reconcile.Result{}, nil
}
```

### Idempotency Guarantees

The entire reconciliation is idempotent:

1. **Read operations** (Get Greeting, Get ConfigMap): Naturally idempotent, no side effects
2. **Calculate desired state**: Pure calculation, no side effects
3. **ConfigMap update**: Only updates if content differs (compare-before-update pattern)
4. **ConfigMap create**: If already exists due to race condition, handled gracefully on next reconcile
5. **Status update**: Only updates if ConfigMap was created/updated
6. **Multiple reconciliations** of the same Greeting in desired state: No unnecessary API calls

**Result:** Running reconciliation multiple times on the same Greeting produces the same outcome without unnecessary operations.

### Finalizer Handling

**No finalizers are used in this operator.**

**Deletion Flow:**
1. User deletes Greeting CR
2. Kubernetes garbage collector automatically deletes ConfigMap (via owner reference)
3. No custom cleanup logic needed

**Rationale:**
- Owner references provide automatic cleanup
- ConfigMaps are simple resources with no external dependencies
- No finalizer complexity needed for this minimal operator

### Requeue Strategy

| Condition | Requeue | Delay | Reason |
|-----------|---------|-------|--------|
| Success (ConfigMap created/updated) | No | N/A | Reconciliation complete, will trigger on next change |
| Success (ConfigMap unchanged) | No | N/A | Already in desired state, no action needed |
| Greeting not found | No | N/A | Resource deleted, nothing to reconcile |
| ConfigMap Get error (network/timeout) | Yes | Exponential backoff (default) | Transient error, retry automatically |
| ConfigMap Create error (RBAC/quota) | Yes | Exponential backoff (default) | May be transient (quota) or permanent (RBAC) - retry |
| ConfigMap Update conflict | Yes | Exponential backoff (default) | Resource modified concurrently, retry with fresh state |
| Status Update conflict | Yes | Exponential backoff (default) | CR modified concurrently, retry with fresh state |

**Exponential Backoff Details:**
- Uses controller-runtime default exponential backoff: 1s → 2s → 4s → 8s → 16s → ... → max 16 minutes
- Automatically applied when Reconcile() returns an error
- No custom requeue logic needed

## Status Management

### Status Fields

```go
// Existing GreetingStatus struct (from CR definition)
type GreetingStatus struct {
    // ConfigMapName is the name of the ConfigMap created for this greeting
    ConfigMapName string `json:"configMapName,omitempty"`

    // LastUpdated is the timestamp when the greeting was last updated (RFC3339 format)
    LastUpdated string `json:"lastUpdated,omitempty"`

    // Ready indicates whether the ConfigMap is successfully created and up-to-date
    Ready bool `json:"ready,omitempty"`
}
```

### Status Phases

**This operator does not use status phases.** The `ready` boolean field provides sufficient state information:

| Ready Value | Meaning |
|-------------|---------|
| `true` | ConfigMap exists and contains the correct greeting message |
| `false` | Reconciliation in progress, failed, or not yet started |

### Conditions

**This operator does not use status conditions.** The simple `ready` boolean is sufficient for this minimal operator.

### Events

**Kubernetes Events are OPTIONAL** for this minimal operator. If implemented, emit the following Normal events:

| Event Type | Reason | Message Template | When |
|------------|--------|------------------|------|
| Normal | ConfigMapCreated | "Created ConfigMap {configmap-name}" | After successfully creating a new ConfigMap |
| Normal | ConfigMapUpdated | "Updated ConfigMap {configmap-name}" | After successfully updating an existing ConfigMap |

**Note:** Events can be skipped to keep the operator implementation simple. They are not critical for functionality.

## External Integrations

**NONE.** This operator only interacts with Kubernetes resources (Greeting CRs and ConfigMaps). No external APIs, databases, or cloud services are used.

## Error Handling

### Error Categories

#### Validation Errors
**Examples:**
- Greeting CR missing required field `recipientName` (caught by CRD schema validation)
- Invalid characters in field values (caught by CRD validation rules)

**Handling:**
These errors are prevented by CRD schema validation at admission time (before CR is created). The reconciliation loop will not encounter validation errors because invalid CRs cannot be created.

**No special handling needed in reconciliation logic.**

#### Transient Errors
**Examples:**
- Network timeout when calling Kubernetes API
- Temporary API server unavailability
- Rate limiting (unlikely with ConfigMaps, but possible)

**Handling:**
1. Log error with context (operation, resource name, error message)
2. Return error from Reconcile() function
3. Controller-runtime automatically requeues with exponential backoff
4. Next reconciliation attempt will retry the operation

```go
// Example handling
if err != nil {
    log.Error(err, "Failed to get ConfigMap (transient)", "name", configMapName, "namespace", namespace)
    return ctrl.Result{}, err  // Triggers automatic requeue
}
```

#### Permanent Errors
**Examples:**
- RBAC permission denied (operator lacks permissions)
- Resource quota exceeded (namespace cannot create more ConfigMaps)
- Update conflict (resource modified concurrently)

**Handling:**
1. Log error with full context
2. Return error from Reconcile() function
3. Controller-runtime requeues with exponential backoff
4. For RBAC errors: Will continue retrying until permissions are fixed
5. For quota errors: Will succeed once quota is available
6. For conflicts: Next reconcile will get fresh resource state and retry

```go
// Example handling
if err != nil {
    if apierrors.IsForbidden(err) {
        log.Error(err, "RBAC permission denied - check operator permissions", "operation", "create", "resource", "ConfigMap")
    } else if apierrors.IsConflict(err) {
        log.V(1).Info("Update conflict, will retry", "resource", configMapName)
    }
    return ctrl.Result{}, err  // Triggers automatic requeue
}
```

**Status Update on Error:**
- Do NOT attempt to set `status.ready = false` on errors
- Adds complexity and may fail too (conflict, network error)
- Users can check operator logs and Kubernetes events for error details
- On successful reconciliation, status will be updated correctly

### Edge Cases

#### Edge Case 1: ConfigMap Deleted Externally
**Scenario:** User or another controller deletes the ConfigMap that was created by the Greeting operator.

**Detection:**
- Operator watches ConfigMaps with owner references
- Deletion triggers reconciliation of the owning Greeting CR
- During reconciliation, ConfigMap not found (Step 3 returns `exists=false`)

**Handling:**
1. Reconciliation detects missing ConfigMap
2. Proceeds to Step 5 (Create ConfigMap)
3. Creates new ConfigMap with same name
4. Updates status with new timestamp
5. Self-healing complete

```go
// Handled automatically by reconciliation flow
// Step 3 returns exists=false → Step 5 creates ConfigMap
```

#### Edge Case 2: ConfigMap Modified Externally
**Scenario:** User or another controller modifies the `data.greeting` field in the ConfigMap.

**Detection:**
- Operator watches ConfigMaps with owner references
- Modification triggers reconciliation of the owning Greeting CR
- During reconciliation, Step 4 detects `currentGreeting != desiredGreeting`

**Handling:**
1. Reconciliation detects different content
2. Updates ConfigMap to restore desired state (Step 4)
3. Updates Greeting status timestamp
4. Self-healing complete

```go
// Handled automatically by Step 4
if currentGreeting != desiredGreeting {
    configMap.Data["greeting"] = desiredGreeting
    r.Update(ctx, configMap)
}
```

#### Edge Case 3: Concurrent Greeting Updates
**Scenario:** User updates Greeting CR while reconciliation is in progress.

**Detection:**
- Status update fails with conflict error
- Error indicates resource was modified since Get

**Handling:**
1. Status update returns conflict error
2. Log error and return error from Reconcile()
3. Controller-runtime requeues
4. Next reconciliation gets fresh Greeting CR with latest spec
5. Reconciles to new desired state

```go
err := r.Status().Update(ctx, greeting)
if err != nil {
    if apierrors.IsConflict(err) {
        log.V(1).Info("Status update conflict, will retry", "greeting", greeting.Name)
    }
    return ctrl.Result{}, err  // Requeue
}
```

#### Edge Case 4: Owner Reference Prevents Manual Delete
**Scenario:** User tries to manually delete the ConfigMap (while Greeting still exists).

**Detection:** Kubernetes API server blocks deletion due to owner reference.

**Handling:**
Kubernetes handles this automatically:
- User must delete the Greeting CR (owner) first
- Or use `kubectl delete --cascade=orphan` to remove owner reference
- Operator does not need special handling

**Recommended User Action:** Delete the Greeting CR, which will automatically delete the ConfigMap via garbage collection.

#### Edge Case 5: Namespace Deletion
**Scenario:** Namespace containing Greeting and ConfigMap is deleted.

**Detection:** Kubernetes garbage collection handles cleanup.

**Handling:**
1. Namespace deletion triggers deletion of all resources in namespace
2. Greeting CR deleted
3. ConfigMap deleted (owner reference ensures this)
4. No operator action needed
5. Reconciliations for deleted resources return NotFound, which is handled gracefully

```go
// Already handled in Step 1
if apierrors.IsNotFound(err) {
    return nil, nil  // Resource deleted, nothing to do
}
```

## RBAC Permissions

### ClusterRole Rules

```yaml
apiVersion: rbac.authorization.k8s.io/v1
kind: ClusterRole
metadata:
  name: greeting-operator-manager
rules:
# Permissions for Greeting custom resources
- apiGroups:
  - greeting.example.com
  resources:
  - greetings
  verbs:
  - get
  - list
  - watch
- apiGroups:
  - greeting.example.com
  resources:
  - greetings/status
  verbs:
  - get
  - update
  - patch
# Permissions for ConfigMaps
- apiGroups:
  - ""
  resources:
  - configmaps
  verbs:
  - get
  - list
  - watch
  - create
  - update
  - patch
```

### Permission Justification

| Resource | Verbs | Justification |
|----------|-------|---------------|
| greetings (greeting.example.com) | get, list, watch | Read Greeting CRs during reconciliation. List and watch are required for controller-runtime to set up informers and trigger reconciliation on changes. |
| greetings/status (greeting.example.com) | get, update, patch | Update the status subresource of Greeting CRs (configMapName, lastUpdated, ready fields). Get is needed to read current status before updating. |
| configmaps ("" API group) | get | Check if ConfigMap exists and read current content during reconciliation (Step 3). |
| configmaps ("" API group) | create | Create new ConfigMaps for Greeting CRs that don't have one yet (Step 5). |
| configmaps ("" API group) | update, patch | Update existing ConfigMaps when Greeting spec changes (Step 4). Patch provides alternative to update for partial modifications. |
| configmaps ("" API group) | list, watch | Required for controller-runtime to set up informers and trigger reconciliation when ConfigMaps are modified or deleted (self-healing). |

**Notes:**
- DELETE permission on ConfigMaps is NOT needed - garbage collection via owner references handles cleanup
- CREATE permission on Greeting CRs is NOT needed - users create Greetings, not the operator
- Events permission (CREATE) is OPTIONAL - can be added if Kubernetes Events are implemented

### Required ServiceAccount

```yaml
apiVersion: v1
kind: ServiceAccount
metadata:
  name: greeting-operator-controller-manager
  namespace: greeting-operator-system
---
apiVersion: rbac.authorization.k8s.io/v1
kind: ClusterRoleBinding
metadata:
  name: greeting-operator-manager-rolebinding
roleRef:
  apiGroup: rbac.authorization.k8s.io
  kind: ClusterRole
  name: greeting-operator-manager
subjects:
- kind: ServiceAccount
  name: greeting-operator-controller-manager
  namespace: greeting-operator-system
```

**Scope:** ClusterRole allows the operator to watch Greetings and manage ConfigMaps in all namespaces. For a namespace-scoped operator, use Role instead of ClusterRole.

## Testing Strategy

### Unit Tests

#### Test Suite: Greeting Message Formatting
**File:** `internal/controller/greeting_controller_test.go`

**Test Cases:**
1. **Test_FormatGreeting_DefaultMessage**
   - **Given:** Greeting with `message=""` (empty, should use default) and `recipientName="World"`
   - **When:** `formatGreeting(greeting)` is called
   - **Then:** Returns `"Hello, World!"`
   - **Mocks:** None (pure function)

2. **Test_FormatGreeting_CustomMessage**
   - **Given:** Greeting with `message="Hi"` and `recipientName="Alice"`
   - **When:** `formatGreeting(greeting)` is called
   - **Then:** Returns `"Hi, Alice!"`
   - **Mocks:** None (pure function)

3. **Test_GenerateConfigMapName**
   - **Given:** Greeting with name `"my-greeting"`
   - **When:** `generateConfigMapName(greeting)` is called
   - **Then:** Returns `"my-greeting-configmap"`
   - **Mocks:** None (pure function)

### Integration Tests (Primary Focus)

Integration tests use controller-runtime's envtest framework, which provides a real Kubernetes API server for testing.

#### Test Suite: Greeting Controller Reconciliation
**File:** `internal/controller/greeting_controller_integration_test.go`

**Setup:**
- Start envtest (simulated Kubernetes API server)
- Install Greeting CRD
- Create controller manager with GreetingReconciler
- Use real Kubernetes client (not fake client)

**Test Cases:**

1. **Test_Reconcile_CreateGreeting_CreatesConfigMap**
   - **Given:** Empty cluster
   - **When:** Create Greeting CR with `recipientName="World"` and `message="Hello"`
   - **Then:**
     - ConfigMap `{greeting-name}-configmap` is created
     - ConfigMap data contains `greeting: "Hello, World!"`
     - ConfigMap has owner reference to Greeting
     - ConfigMap has expected labels
     - Greeting status fields are set: `configMapName`, `lastUpdated`, `ready=true`
   - **Verification:** Get ConfigMap and Greeting, assert fields match expectations

2. **Test_Reconcile_UpdateGreetingSpec_UpdatesConfigMap**
   - **Given:** Greeting CR exists with ConfigMap already created
   - **When:** Update Greeting spec: change `recipientName` from "World" to "Alice"
   - **Then:**
     - ConfigMap data is updated to `greeting: "Hello, Alice!"`
     - Greeting status `lastUpdated` timestamp is updated
     - Greeting status `ready` remains `true`
   - **Verification:** Get ConfigMap, assert new greeting text. Compare timestamps.

3. **Test_Reconcile_IdempotentReconciliation_NoUnnecessaryUpdates**
   - **Given:** Greeting CR exists with ConfigMap in desired state
   - **When:** Trigger reconciliation again (no spec changes)
   - **Then:**
     - ConfigMap is NOT updated (no new resource version)
     - Status is NOT updated (lastUpdated timestamp unchanged)
     - Reconciliation completes successfully
   - **Verification:** Record ConfigMap and Greeting resource versions before/after, assert they are unchanged

4. **Test_Reconcile_StatusUpdated_AllFields**
   - **Given:** Empty cluster
   - **When:** Create Greeting CR
   - **Then:**
     - Status field `configMapName` equals `"{greeting-name}-configmap"`
     - Status field `lastUpdated` is valid RFC3339 timestamp and recent (within last minute)
     - Status field `ready` equals `true`
   - **Verification:** Get Greeting, parse timestamp, assert all fields

5. **Test_Reconcile_ConfigMapDeleted_SelfHealing**
   - **Given:** Greeting CR exists with ConfigMap already created
   - **When:** Manually delete the ConfigMap
   - **Then:**
     - Reconciliation is triggered (watch on ConfigMap)
     - ConfigMap is recreated with correct data
     - Greeting status `lastUpdated` is updated
   - **Verification:** Delete ConfigMap, wait for reconciliation, assert ConfigMap exists again with correct content

6. **Test_Reconcile_OwnerReference_GarbageCollection**
   - **Given:** Greeting CR exists with ConfigMap already created
   - **When:** Delete the Greeting CR
   - **Then:**
     - ConfigMap is automatically deleted by Kubernetes garbage collector
     - No orphaned ConfigMap remains
   - **Verification:** Delete Greeting, wait, assert ConfigMap no longer exists

**Mocking:**
- No external systems to mock (operator only uses Kubernetes API)
- Envtest provides real API server, no need for fake client in integration tests

### E2E Tests (Optional)

**E2E tests are OPTIONAL** for this minimal testing operator. Integration tests with envtest provide sufficient validation of reconciliation logic.

If E2E tests are implemented (for real cluster validation):

#### Test Suite: Greeting Operator E2E
**Environment:** Real Kubernetes cluster (kind, minikube, or cloud cluster)

**Test Cases:**
1. **Test_E2E_FullLifecycle**
   - Deploy operator to cluster
   - Create Greeting CR
   - Verify ConfigMap created
   - Update Greeting spec
   - Verify ConfigMap updated
   - Delete Greeting
   - Verify ConfigMap deleted
   - Cleanup: Uninstall operator

**Value:** Validates deployment manifests, RBAC in real environment, and actual garbage collection behavior.

### Test Data and Fixtures

**Greeting CR Fixture:**
```yaml
apiVersion: greeting.example.com/v1alpha1
kind: Greeting
metadata:
  name: test-greeting
  namespace: default
spec:
  recipientName: World
  message: Hello
```

**Expected ConfigMap Fixture:**
```yaml
apiVersion: v1
kind: ConfigMap
metadata:
  name: test-greeting-configmap
  namespace: default
  labels:
    app.kubernetes.io/managed-by: greeting-operator
    greeting.example.com/greeting-name: test-greeting
  ownerReferences:
  - apiVersion: greeting.example.com/v1alpha1
    kind: Greeting
    name: test-greeting
    controller: true
    blockOwnerDeletion: true
data:
  greeting: "Hello, World!"
```

### Coverage Goals

- **Unit Tests:** Cover helper functions (greeting formatting, name generation)
- **Integration Tests:** Cover all reconciliation logic, status updates, error handling, self-healing
- **Overall Coverage Goal:** >80% code coverage for controller package

**Priority:** Integration tests are most important for operators. Focus effort there.

## Performance & Scale

### Expected Scale
- **Target:** Handle 10-100 Greeting CRs comfortably
- **Purpose:** This is a testing/demo operator, not designed for massive scale
- **Reconciliation Frequency:** Event-driven (on Greeting/ConfigMap changes)
- **No periodic reconciliation configured**

### Rate Limiting
**Use default controller-runtime rate limiting settings:**
- No custom rate limiting needed
- Default workqueue rate limiter handles exponential backoff

```go
// No custom configuration needed - controller-runtime defaults are sufficient
```

### Timeout Configuration

| Operation | Timeout | Justification |
|-----------|---------|---------------|
| Kubernetes API calls (Get, Create, Update) | 30s (default) | ConfigMap operations are fast, default timeout is appropriate |
| Overall reconciliation | None (relies on context from manager) | Simple reconciliation logic completes quickly (<1s typically) |

**Use default timeouts from Kubernetes client and controller-runtime.** No custom timeout configuration needed.

### Parallelism

**Strategy:** Sequential (single worker)

**Rationale:**
- Operations are simple and fast (ConfigMap create/update)
- Low expected scale (10-100 CRs)
- Single worker reduces complexity and potential for race conditions
- Can be increased later if needed

**Implementation:**
```go
// In main.go or controller setup
mgr, err := ctrl.NewManager(ctrl.GetConfigOrDie(), ctrl.Options{
    // ... other options ...
})

// Default: single worker per controller
if err = (&controller.GreetingReconciler{
    Client: mgr.GetClient(),
    Scheme: mgr.GetScheme(),
}).SetupWithManager(mgr); err != nil {
    // ...
}

// To increase concurrency (if needed later):
// Use controller builder options:
// .WithOptions(controller.Options{MaxConcurrentReconciles: 5})
```

**Note:** Even with single worker, multiple Greeting CRs are reconciled (one at a time). Only prevents concurrent reconciliation of the same Greeting.

### Resource Limits

**Operator Pod Resource Configuration:**
```yaml
resources:
  requests:
    memory: 64Mi
    cpu: 100m
  limits:
    memory: 128Mi
    cpu: 200m
```

**Justification:**
- **Memory:** ConfigMaps and Greetings are small objects, operator has minimal in-memory cache
- **CPU:** Simple string operations and API calls, no heavy computation
- **Conservative limits** suitable for lightweight testing operator

**Other Limits:**
- Use default goroutine pool settings from controller-runtime
- Use default connection pool settings from Kubernetes client
- No custom tuning needed for this simple operator

### Caching

**Use controller-runtime's default caching:**
- Informers cache Greeting CRs and ConfigMaps automatically
- Reduces API server load for watch and list operations
- No custom caching configuration needed

## Observability

### Logging

#### Log Levels

**INFO Level** (visible in production):
- Reconciliation started: `"Reconciling Greeting {name} in namespace {namespace}"`
- ConfigMap created: `"Created ConfigMap {configmap-name} for Greeting {name}"`
- ConfigMap updated: `"Updated ConfigMap {configmap-name} for Greeting {name}"`
- No change needed: `"ConfigMap {configmap-name} already matches desired state"`

**DEBUG Level** (detailed debugging, use `--zap-log-level=debug`):
- Formatted greeting message: `"Formatted greeting: {greeting-text}"`
- ConfigMap comparison details: `"Comparing ConfigMap content: current={current}, desired={desired}"`
- Owner reference details

**ERROR Level** (failures):
- ConfigMap Get failed: `"Failed to get ConfigMap: {error}"`
- ConfigMap Create/Update failed: `"Failed to create/update ConfigMap: {error}"`
- Status update failed: `"Failed to update Greeting status: {error}"`
- Greeting Get failed: `"Failed to get Greeting: {error}"`

**Sensitive Data Handling:**
- No sensitive data in this operator (greeting messages are not secrets)
- No redaction needed

#### Example Logging Code

```go
// Use controller-runtime's logr (structured logging)
import (
    "github.com/go-logr/logr"
    ctrl "sigs.k8s.io/controller-runtime"
)

func (r *GreetingReconciler) Reconcile(ctx context.Context, req ctrl.Request) (ctrl.Result, error) {
    log := log.FromContext(ctx)

    // INFO level
    log.Info("Reconciling Greeting", "greetingName", req.Name, "namespace", req.Namespace)

    // DEBUG level (automatically filtered unless --zap-log-level=debug)
    log.V(1).Info("Formatted greeting", "greetingText", greetingText)

    // ERROR level
    if err != nil {
        log.Error(err, "Failed to create ConfigMap",
            "configMapName", configMapName,
            "namespace", greeting.Namespace)
        return ctrl.Result{}, err
    }

    // INFO level success
    log.Info("Created ConfigMap",
        "greetingName", greeting.Name,
        "configMapName", configMapName,
        "namespace", greeting.Namespace)

    return ctrl.Result{}, nil
}
```

**Structured Logging Key-Value Pairs:**
- `greetingName`: Name of the Greeting CR
- `namespace`: Namespace of the resource
- `configMapName`: Name of the ConfigMap
- `greetingText`: Formatted greeting message (debug level)
- Error context in error logs

### Metrics

**Use controller-runtime's default metrics** (automatically provided via `/metrics` endpoint):

Default metrics include:
- `controller_runtime_reconcile_total`: Total number of reconciliations per controller
- `controller_runtime_reconcile_errors_total`: Total reconciliation errors per controller
- `controller_runtime_reconcile_time_seconds`: Histogram of reconciliation duration
- `workqueue_*`: Workqueue metrics (depth, latency, retries)

**No custom metrics needed** for this testing operator. Default metrics provide sufficient observability.

**Metrics Endpoint:** Exposed on port 8080 (default) at `/metrics` path (Prometheus format)

### Events

**Kubernetes Events are OPTIONAL** for this minimal operator. Can be skipped to keep implementation simple.

**If implemented**, emit the following events:

```go
// Example event emission (requires event recorder setup in controller)
r.Recorder.Event(greeting, corev1.EventTypeNormal, "ConfigMapCreated",
    fmt.Sprintf("Created ConfigMap %s", configMapName))

r.Recorder.Event(greeting, corev1.EventTypeNormal, "ConfigMapUpdated",
    fmt.Sprintf("Updated ConfigMap %s", configMapName))
```

**Events to emit:**

| Event Type | Reason | Message Template | When |
|------------|--------|------------------|------|
| Normal | ConfigMapCreated | "Created ConfigMap {name}" | After successful ConfigMap creation |
| Normal | ConfigMapUpdated | "Updated ConfigMap {name}" | After successful ConfigMap update |

**Note:** Events are visible via `kubectl describe greeting {name}`. Useful for user-facing feedback but not required for operator functionality.

### Distributed Tracing

**Not applicable** for this minimal operator. No distributed tracing instrumentation needed.

For production operators, consider integrating OpenTelemetry for tracing reconciliation flows.

## Dependencies

### Go Dependencies

```go
// go.mod additions (generated by operator-sdk)
require (
    k8s.io/apimachinery v0.29.0  // Kubernetes API types
    k8s.io/client-go v0.29.0     // Kubernetes client library
    sigs.k8s.io/controller-runtime v0.17.0  // Controller runtime framework
)
```

**Notes:**
- Exact versions determined by operator-sdk initialization
- Use whatever operator-sdk generates - no custom version constraints needed
- controller-runtime and client-go versions must be compatible

### Dependency Matrix

| Dependency | Version | Min Kubernetes | License | Purpose |
|------------|---------|----------------|---------|---------|
| controller-runtime | v0.17.x | 1.25 | Apache 2.0 | Operator framework, reconciliation loop, informers |
| client-go | v0.29.x | 1.25 | Apache 2.0 | Kubernetes API client library |
| apimachinery | v0.29.x | 1.25 | Apache 2.0 | Kubernetes API types (metav1, ObjectMeta, etc.) |
| operator-sdk | v1.34.x | 1.25 | Apache 2.0 | Operator scaffolding and build tools (dev dependency) |

### Compatibility Validation

**Kubernetes API Compatibility:**
- Minimum Kubernetes: **1.25**
- Maximum Kubernetes: **1.29+** (current stable)
- API features required: None beyond GA APIs (ConfigMap v1, CRDs)
- Feature gates: None required

**Go Version:**
- Minimum Go: **1.21** (or as required by operator-sdk)
- Use version recommended by operator-sdk initialization

**Compatibility Testing:**
- Test with one recent Kubernetes version (e.g., 1.28 or 1.29)
- Operator should work with any Kubernetes 1.25+ cluster
- Comprehensive matrix testing not needed for this testing operator

**Known Compatibility Issues:**
- None

## Implementation Notes

### Code Structure

```
greeting-operator/
├── api/
│   └── v1alpha1/
│       ├── greeting_types.go        # Greeting CR definition (already exists)
│       └── zz_generated.deepcopy.go # Generated code
├── internal/
│   └── controller/
│       ├── greeting_controller.go              # Main reconciliation logic (implement here)
│       ├── greeting_controller_test.go         # Unit tests
│       └── greeting_controller_integration_test.go  # Integration tests
├── config/
│   ├── crd/                         # Generated CRD YAML
│   ├── rbac/                        # RBAC manifests (ClusterRole, RoleBinding)
│   └── manager/                     # Operator deployment manifests
├── main.go                          # Operator entrypoint
├── Makefile                         # Build targets
└── go.mod                           # Go dependencies
```

### Key Functions

```go
// internal/controller/greeting_controller.go

// Main reconciliation function
func (r *GreetingReconciler) Reconcile(ctx context.Context, req ctrl.Request) (ctrl.Result, error)

// Helper function: Format greeting message
func formatGreeting(greeting *greetingv1alpha1.Greeting) string

// Helper function: Generate ConfigMap name
func generateConfigMapName(greetingName string) string

// Helper function: Create ConfigMap object
func (r *GreetingReconciler) createConfigMap(greeting *greetingv1alpha1.Greeting, greetingText string) *corev1.ConfigMap

// Helper function: Update status (only if ConfigMap changed)
func (r *GreetingReconciler) updateStatus(ctx context.Context, greeting *greetingv1alpha1.Greeting, configMapName string) error

// Setup function: Register controller with manager
func (r *GreetingReconciler) SetupWithManager(mgr ctrl.Manager) error
```

### Best Practices

1. **Use structured logging:** Always use logr with key-value pairs, not fmt.Printf
2. **Handle NotFound gracefully:** Check `apierrors.IsNotFound(err)` and return nil, nil for deleted resources
3. **Use owner references:** Set owner reference on ConfigMaps for automatic garbage collection
4. **Compare before updating:** Only call Update() if content actually differs (idempotency)
5. **Return errors for requeue:** Let controller-runtime handle exponential backoff, don't implement custom retry logic
6. **Update status separately:** Use `r.Status().Update()` for status subresource, not `r.Update()`
7. **Use context:** Pass context through all API calls for cancellation support
8. **Test with envtest:** Integration tests with envtest catch real reconciliation bugs
9. **Keep it simple:** This is a testing operator - avoid over-engineering
10. **Document with comments:** Add godoc comments to exported functions and types

### Code Generation

After modifying `api/v1alpha1/greeting_types.go`, regenerate code:

```bash
make generate  # Generate deepcopy code
make manifests # Generate CRD YAML and RBAC manifests
```

### Building and Testing

```bash
# Run unit and integration tests
make test

# Build operator binary
make build

# Install CRDs to cluster
make install

# Deploy operator to cluster
make deploy

# Run operator locally (for development)
make run

# Uninstall CRDs and operator
make uninstall
```

## Open Questions

None. All technical details have been gathered and documented.

## References

- **Greeting CR Specification:** `/home/lhadad/go/bin/src/github.com/operator-blueprint/cr-Greeting.md`
- **Operator PRD:** `/home/lhadad/go/bin/src/github.com/operator-blueprint/operator-prd.md`
- **controller-runtime Documentation:** https://pkg.go.dev/sigs.k8s.io/controller-runtime
- **Kubebuilder Book:** https://book.kubebuilder.io/
- **Operator SDK Documentation:** https://sdk.operatorframework.io/

---

**Status:** Ready for implementation by Developer agent

**Next Steps:**
1. Developer agent implements controller logic following this spec
2. Implement helper functions (formatGreeting, generateConfigMapName, createConfigMap)
3. Implement main Reconcile() function following the 7-step flow
4. Implement SetupWithManager() to watch Greetings and ConfigMaps
5. Write unit tests for helper functions
6. Write integration tests using envtest
7. Test operator in local cluster (kind/minikube)
8. Verify self-healing and garbage collection behavior
9. Update operator documentation
