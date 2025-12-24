# Greeting Operator

A Kubernetes operator that manages personalized greeting messages stored in ConfigMaps. This operator demonstrates basic operator development patterns including Custom Resource management, ConfigMap lifecycle, status tracking, and declarative configuration.

## Description

The greeting-operator simplifies the creation and management of greeting message ConfigMaps in Kubernetes. Instead of manually creating and updating ConfigMaps with greeting messages, users can declaratively define Greeting resources, and the operator automatically handles all ConfigMap lifecycle management.

### Features

- **Automatic ConfigMap Management**: Creates and updates ConfigMaps based on Greeting CR specifications
- **Owner References**: Automatic cleanup of ConfigMaps when Greeting resources are deleted
- **Self-Healing**: Automatically recreates ConfigMaps if they are manually deleted
- **Status Tracking**: Reports ConfigMap name, last update timestamp, and ready state
- **Default Values**: Sensible defaults for the greeting message ("Hello")
- **Validation**: CRD-based schema validation for all fields

## Getting Started

### Prerequisites

- Kubernetes cluster (1.21+)
- kubectl configured to access your cluster
- Go 1.23+ (for development)

### Installation

1. Install the CRDs into the cluster:

```bash
make install
```

2. Deploy the operator to the cluster:

```bash
make deploy
```

3. Verify the operator is running:

```bash
kubectl get pods -n greeting-operator-system
```

### Quick Start

1. Create a simple Greeting resource:

```bash
kubectl apply -f config/samples/greeting_minimal.yaml
```

2. Check the Greeting status:

```bash
kubectl get greetings
```

Expected output:
```
NAME               RECIPIENT    MESSAGE   READY   CONFIGMAP                AGE
minimal-greeting   Kubernetes   Hello     true    minimal-greeting-configmap   5s
```

3. View the created ConfigMap:

```bash
kubectl get configmap minimal-greeting-configmap -o yaml
```

The ConfigMap will contain:
```yaml
data:
  greeting: "Hello, Kubernetes!"
```

## Usage Examples

### Minimal Example (Default Message)

This example uses only the required `recipientName` field. The `message` field defaults to "Hello".

```yaml
apiVersion: greeting.example.com/v1alpha1
kind: Greeting
metadata:
  name: simple-greeting
spec:
  recipientName: "World"
```

Result: ConfigMap with greeting "Hello, World!"

### Custom Message Example

This example specifies both `recipientName` and `message` fields:

```yaml
apiVersion: greeting.example.com/v1alpha1
kind: Greeting
metadata:
  name: welcome-greeting
spec:
  recipientName: "Alice"
  message: "Welcome"
```

Result: ConfigMap with greeting "Welcome, Alice!"

### Updating a Greeting

To update an existing greeting, modify the spec fields:

```bash
kubectl edit greeting simple-greeting
```

Change `recipientName` to "Universe", and the operator will automatically update the ConfigMap.

### Viewing Status

Check the status of a Greeting resource:

```bash
kubectl get greeting simple-greeting -o yaml
```

Status fields include:
- `configMapName`: Name of the managed ConfigMap
- `lastUpdated`: Timestamp of last update
- `ready`: Boolean indicating if ConfigMap is up-to-date

## API Reference

### Greeting

The Greeting custom resource represents a personalized greeting message.

#### Spec Fields

- `recipientName` (string, required): The name of the person or entity to greet
  - Validation: 1-100 characters
  - Example: "World", "Alice", "Kubernetes User"

- `message` (string, optional): The greeting message prefix
  - Default: "Hello"
  - Validation: 0-100 characters
  - Example: "Hello", "Welcome", "Greetings"

#### Status Fields

- `configMapName` (string): Name of the created ConfigMap (format: `{greeting-name}-configmap`)
- `lastUpdated` (timestamp): When the ConfigMap was last updated
- `ready` (boolean): Whether the ConfigMap exists and is up-to-date

### ConfigMap Format

The operator creates ConfigMaps with the following structure:

```yaml
apiVersion: v1
kind: ConfigMap
metadata:
  name: {greeting-name}-configmap
  namespace: {greeting-namespace}
  ownerReferences:
    - apiVersion: greeting.example.com/v1alpha1
      kind: Greeting
      name: {greeting-name}
      controller: true
      blockOwnerDeletion: true
data:
  greeting: "{message}, {recipientName}!"
```

## Operator Behavior

### Creation

When a Greeting CR is created:
1. Operator creates a ConfigMap named `{greeting-name}-configmap`
2. ConfigMap contains formatted greeting: `"{message}, {recipientName}!"`
3. Owner reference is set for automatic cleanup
4. Status is updated with ConfigMap name, timestamp, and ready=true

### Updates

When a Greeting CR is updated:
1. Operator detects spec changes
2. Updates the existing ConfigMap with new greeting message
3. Updates `lastUpdated` timestamp in status
4. Maintains ready=true if update succeeds

### Deletion

When a Greeting CR is deleted:
1. Kubernetes garbage collection automatically deletes the ConfigMap (via owner reference)
2. No manual cleanup required

### Self-Healing

If a ConfigMap is deleted manually:
1. Operator detects the deletion (via watch)
2. Automatically recreates the ConfigMap
3. Restores the greeting message from the Greeting spec

## Development

### Running Tests

Run unit and integration tests:

```bash
make test
```

### Running Locally

Run the operator locally (without deploying to cluster):

```bash
make install  # Install CRDs
make run      # Run controller locally
```

### Building

Build the operator binary:

```bash
make build
```

Build the Docker image:

```bash
make docker-build IMG=<your-registry>/greeting-operator:tag
```

### Deployment

Deploy to cluster:

```bash
make deploy IMG=<your-registry>/greeting-operator:tag
```

Undeploy from cluster:

```bash
make undeploy
```

### Project Structure

```
.
├── api/v1alpha1/           # API definitions (Greeting types)
├── cmd/                    # Main entry point
├── config/                 # Deployment manifests
│   ├── crd/               # CustomResourceDefinitions
│   ├── rbac/              # RBAC manifests
│   ├── manager/           # Operator deployment
│   └── samples/           # Example Greeting CRs
├── internal/controller/   # Controller logic
└── test/                  # Test utilities
```

## Troubleshooting

### Greeting Status Not Ready

If `ready` is false, check:
1. Operator logs: `kubectl logs -n greeting-operator-system deployment/greeting-operator-controller-manager`
2. Greeting events: `kubectl describe greeting <name>`
3. RBAC permissions: Ensure operator has permissions to create/update ConfigMaps

### ConfigMap Not Created

Possible causes:
1. Operator not running: Check pod status in `greeting-operator-system` namespace
2. Invalid spec: Check `recipientName` is provided and meets validation requirements
3. RBAC issues: Verify ClusterRole has ConfigMap permissions

### Self-Healing Not Working

If deleted ConfigMaps aren't recreated:
1. Verify operator is watching ConfigMaps (check controller setup)
2. Check operator logs for reconciliation errors
3. Ensure ConfigMap had correct owner reference

## Contributing

This is a reference implementation for testing operator development workflows.

## License

Copyright 2025.

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
