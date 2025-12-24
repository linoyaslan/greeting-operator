# Custom Resource Definition: Greeting

## Metadata
- **CR Kind**: Greeting
- **Operator**: Greeting Operator (Testing/Demo)
- **Scope**: Namespaced
- **Created**: 2025-12-24
- **Status**: Ready for Implementation

## API Structure

This section defines the Kubernetes API structure for this Custom Resource.

- **Kind**: `Greeting`
- **Group**: `greeting`
- **Domain**: `example.com`
- **Version**: `v1alpha1`
- **Full API Group**: `greeting.example.com`
- **Full API**: `greeting.example.com/v1alpha1`
- **CRD Name**: `greetings.greeting.example.com`

## Overview

### Purpose
The Greeting CR represents a personalized greeting message stored in a Kubernetes ConfigMap. It provides a declarative, automated way to define and maintain greeting messages without manually managing ConfigMaps. When a user creates a Greeting resource, the operator automatically handles the creation, updates, and cleanup of the associated ConfigMap.

### Use Case
This is a minimal testing/demo operator designed to illustrate basic Kubernetes operator patterns. It demonstrates Custom Resource management, ConfigMap creation, status tracking, and declarative configuration.

### Relationships
This CR has no relationships with other Custom Resources. It operates independently and manages only ConfigMap resources.

## API Specification

### Complete Type Definition

```go
package v1alpha1

import (
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

// GreetingSpec defines the desired state of Greeting
type GreetingSpec struct {
	// RecipientName is the name of the person or entity to greet (required).
	// The operator will format the greeting as "{Message}, {RecipientName}!".
	// +kubebuilder:validation:Required
	// +kubebuilder:validation:MinLength=1
	// +kubebuilder:validation:MaxLength=100
	RecipientName string `json:"recipientName"`

	// Message is the greeting message prefix (optional, defaults to "Hello").
	// The operator will format the greeting as "{Message}, {RecipientName}!".
	// +optional
	// +kubebuilder:default="Hello"
	// +kubebuilder:validation:MaxLength=100
	Message string `json:"message,omitempty"`
}

// GreetingStatus defines the observed state of Greeting
type GreetingStatus struct {
	// ConfigMapName is the name of the ConfigMap created by the operator.
	// Format: "{greeting-cr-name}-configmap"
	// +optional
	ConfigMapName string `json:"configMapName,omitempty"`

	// LastUpdated is the timestamp when the ConfigMap was last updated.
	// Formatted as RFC3339 (e.g., "2025-12-24T10:30:00Z").
	// +optional
	LastUpdated metav1.Time `json:"lastUpdated,omitempty"`

	// Ready indicates whether the ConfigMap has been successfully created
	// and is up-to-date with the spec.
	// True: ConfigMap exists and matches the desired state.
	// False: ConfigMap does not exist or is being reconciled.
	// +optional
	Ready bool `json:"ready,omitempty"`
}

// +kubebuilder:object:root=true
// +kubebuilder:subresource:status
// +kubebuilder:resource:scope=Namespaced

// Greeting is the Schema for the greetings API
type Greeting struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`

	Spec   GreetingSpec   `json:"spec,omitempty"`
	Status GreetingStatus `json:"status,omitempty"`
}

// +kubebuilder:object:root=true

// GreetingList contains a list of Greeting
type GreetingList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	Items           []Greeting `json:"items"`
}

func init() {
	SchemeBuilder.Register(&Greeting{}, &GreetingList{})
}
```

## Spec Fields

### Field: `recipientName`
- **Type:** `string`
- **Required:** Yes
- **Description:** The name of the person or entity to greet. This field is combined with the `message` field to create the final greeting stored in the ConfigMap. The operator formats the greeting as `"{message}, {recipientName}!"`.
- **Validation:**
  - Must be a non-empty string (minimum length: 1 character)
  - Maximum length: 100 characters
- **Default:** N/A (required field)
- **Immutable:** No (can be updated after CR creation)
- **Example:** `"World"`, `"Alice"`, `"Kubernetes User"`

### Field: `message`
- **Type:** `string`
- **Required:** No (optional)
- **Description:** The greeting message prefix. This field is combined with the `recipientName` field to create the final greeting stored in the ConfigMap. The operator formats the greeting as `"{message}, {recipientName}!"`. If not specified, defaults to "Hello".
- **Validation:**
  - Maximum length: 100 characters
- **Default:** `"Hello"`
- **Immutable:** No (can be updated after CR creation)
- **Example:** `"Hello"`, `"Welcome"`, `"Greetings"`

### Nested Types

No nested types are used in this CR. Both spec fields are simple string types.

### Field Dependencies

No field dependencies exist. Both fields operate independently, and there are no mutually exclusive fields.

### Formatting Logic

The operator combines the two spec fields to create a greeting string stored in the ConfigMap:

**Format:** `"{message}, {recipientName}!"`

**Examples:**
- `recipientName="World"`, `message="Hello"` (or default) → ConfigMap contains `greeting="Hello, World!"`
- `recipientName="Alice"`, `message="Welcome"` → ConfigMap contains `greeting="Welcome, Alice!"`
- `recipientName="Bob"`, `message="Hi"` → ConfigMap contains `greeting="Hi, Bob!"`

The formatted greeting is stored in the ConfigMap's `data` section under the key `greeting`.

## Status Fields

### Field: `configMapName`
- **Type:** `string`
- **Description:** The name of the ConfigMap created and managed by the operator for this Greeting resource. The ConfigMap name follows the format `"{greeting-cr-name}-configmap"`.
- **Populated By:** Set during reconciliation after successful ConfigMap creation
- **Purpose:** Helps users quickly identify which ConfigMap is managed by this Greeting resource without needing to query for ConfigMaps
- **Example:** If the Greeting CR is named `my-greeting`, the value will be `"my-greeting-configmap"`

### Field: `lastUpdated`
- **Type:** `metav1.Time` (formatted as RFC3339 string)
- **Description:** The timestamp when the ConfigMap was last created or updated by the operator. This helps users track when changes to the Greeting spec were applied to the ConfigMap.
- **Populated By:** Set during reconciliation after each successful ConfigMap creation or update
- **Purpose:** Provides visibility into when the ConfigMap was last synchronized with the Greeting spec
- **Example:** `"2025-12-24T10:30:00Z"`

### Field: `ready`
- **Type:** `boolean`
- **Description:** Indicates whether the ConfigMap has been successfully created and is up-to-date with the current Greeting spec.
- **Populated By:** Set during every reconciliation
- **Meaning:**
  - `true`: The ConfigMap exists and its content matches the desired state from the Greeting spec
  - `false`: The ConfigMap does not exist yet, is being created/updated, or reconciliation failed
- **Purpose:** Provides a simple health check for the Greeting resource
- **Example:** `true`

### Status Phases

This CR does not use status phases. The simple `ready` boolean field is sufficient for tracking the state of the Greeting resource and its associated ConfigMap.

### Status Conditions

This CR does not use Kubernetes Conditions arrays. For this minimal testing operator, the three status fields (`configMapName`, `lastUpdated`, `ready`) provide sufficient information for users to understand the state of their Greeting resource without the added complexity of condition arrays.

## Validation Rules

### Admission Validation

All validation is performed at admission time through CRD schema validation (OpenAPI v3 schema). No validating webhook is required.

**Validation Rules:**
- `recipientName`:
  - Must be provided (required field)
  - Must be a string type
  - Minimum length: 1 character
  - Maximum length: 100 characters
- `message`:
  - Optional field
  - Must be a string type if provided
  - Maximum length: 100 characters
  - Default value: "Hello" (applied if omitted)

**User Experience:**
When users create or update a Greeting resource, Kubernetes will immediately reject the request if validation fails, providing clear error messages:
- If `recipientName` is missing: Error indicating the required field is missing
- If `recipientName` is empty or exceeds 100 characters: Error indicating validation constraint violation
- If `message` exceeds 100 characters: Error indicating validation constraint violation

### Reconciliation Validation

No additional validation is performed during reconciliation. All necessary validation is handled at admission time by the CRD schema.

### Cross-Field Validation

No cross-field validation is required. The two spec fields (`recipientName` and `message`) operate independently without dependencies or constraints between them.

## Examples

### Minimal Example

This example shows a Greeting resource with only the required `recipientName` field. The `message` field will default to "Hello".

```yaml
apiVersion: greeting.example.com/v1alpha1
kind: Greeting
metadata:
  name: simple-greeting
  namespace: default
spec:
  recipientName: "World"
```

**Result:**
The operator will create a ConfigMap named `simple-greeting-configmap` containing:
```yaml
data:
  greeting: "Hello, World!"
```

**Expected Status:**
```yaml
status:
  configMapName: simple-greeting-configmap
  lastUpdated: "2025-12-24T10:30:00Z"
  ready: true
```

### Complete Example

This example shows a Greeting resource with both the required `recipientName` field and the optional `message` field.

```yaml
apiVersion: greeting.example.com/v1alpha1
kind: Greeting
metadata:
  name: custom-greeting
  namespace: default
spec:
  recipientName: "Alice"
  message: "Welcome"
```

**Result:**
The operator will create a ConfigMap named `custom-greeting-configmap` containing:
```yaml
data:
  greeting: "Welcome, Alice!"
```

**Expected Status:**
```yaml
status:
  configMapName: custom-greeting-configmap
  lastUpdated: "2025-12-24T10:30:00Z"
  ready: true
```

### Common Patterns

Since this is a simple testing/demo operator, there are no complex configuration patterns. Common usage includes:

#### Pattern 1: Default Greeting
Users who want a standard "Hello" greeting only need to specify the recipient:
```yaml
apiVersion: greeting.example.com/v1alpha1
kind: Greeting
metadata:
  name: default-hello
spec:
  recipientName: "Kubernetes"
```
Result: `"Hello, Kubernetes!"`

#### Pattern 2: Custom Message
Users can customize the greeting message for different contexts:
```yaml
apiVersion: greeting.example.com/v1alpha1
kind: Greeting
metadata:
  name: welcome-message
spec:
  recipientName: "New User"
  message: "Welcome"
```
Result: `"Welcome, New User!"`

#### Pattern 3: Testing and Demos
Multiple Greeting resources can coexist in the same namespace, each creating its own ConfigMap:
```yaml
apiVersion: greeting.example.com/v1alpha1
kind: Greeting
metadata:
  name: test-greeting-1
spec:
  recipientName: "Test 1"
  message: "Hi"
---
apiVersion: greeting.example.com/v1alpha1
kind: Greeting
metadata:
  name: test-greeting-2
spec:
  recipientName: "Test 2"
  message: "Hello"
```

**Common Use Cases:**
- Welcome messages for demos
- Test greetings for operator development
- Example resources for documentation and tutorials
- Simple ConfigMap management demonstrations

**Naming Conventions:**
No special naming conventions are required. Users can name their Greeting resources using any valid Kubernetes resource name that makes sense for their use case.

## Implementation Notes

### Code Structure

**CR Definition:**
- File: `api/v1alpha1/greeting_types.go`
- Contains: `Greeting`, `GreetingSpec`, `GreetingStatus`, `GreetingList` type definitions
- Kubebuilder markers for CRD generation and validation

**Webhook (Not Required):**
Since all validation is handled via CRD schema validation, no webhook implementation is needed for this CR.

**Defaulting (Handled by CRD):**
The default value for the `message` field (`"Hello"`) is specified using the kubebuilder marker `+kubebuilder:default="Hello"`. Kubernetes will apply this default automatically at admission time.

### CRD Generation

Use `controller-gen` to generate the CRD YAML:
```bash
controller-gen crd:crdVersions=v1 paths=./api/v1alpha1 output:crd:artifacts:config=config/crd/bases
```

The generated CRD will include:
- OpenAPI v3 schema validation (required fields, length constraints)
- Default value for `message` field
- Status subresource enabled
- Namespaced scope

### Key Considerations

1. **Simplicity First**: This CR is intentionally minimal to serve as a testing/demo operator. Avoid adding unnecessary complexity.

2. **Status Subresource**: The `+kubebuilder:subresource:status` marker ensures that spec and status updates are handled separately, following Kubernetes best practices.

3. **Validation Strategy**: CRD schema validation provides immediate feedback to users without requiring webhook infrastructure. This approach is simpler and suitable for the validation needs of this CR.

4. **Immutability**: Both spec fields are mutable, allowing users to update the greeting message or recipient after creation. The operator will reconcile and update the ConfigMap accordingly.

5. **ConfigMap Naming**: The ConfigMap name format (`{greeting-name}-configmap`) ensures uniqueness per Greeting resource and makes the relationship clear.

6. **No Finalizers Specified Here**: The CR definition doesn't mandate finalizers, but the reconciliation logic (designed separately) should add a finalizer to ensure proper ConfigMap cleanup when a Greeting is deleted.

7. **Thread-Safe**: Since both spec fields are simple strings with no complex nested structures, there are no concurrency concerns at the CR level.

8. **Status Updates**: The controller should use the status subresource endpoint (`/status`) when updating status fields to avoid conflicts with spec updates.

## References

- [Kubernetes API Conventions](https://github.com/kubernetes/community/blob/master/contributors/devel/sig-architecture/api-conventions.md)
- [Kubebuilder CRD Generation](https://book.kubebuilder.io/reference/generating-crd.html)
- [Kubebuilder Markers](https://book.kubebuilder.io/reference/markers.html)
- [OpenAPI v3 Validation](https://kubernetes.io/docs/tasks/extend-kubernetes/custom-resources/custom-resource-definitions/#validation)

---

**Status:** Ready for implementation

**Next Steps:**
1. Generate CRD using `controller-gen`
2. Apply CRD to Kubernetes cluster
3. Design the reconciliation feature/workflow that manages Greeting resources and their ConfigMaps
4. Implement controller logic
5. Add unit and integration tests
