/*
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
*/

package v1alpha1

import (
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

// EDIT THIS FILE!  THIS IS SCAFFOLDING FOR YOU TO OWN!
// NOTE: json tags are required.  Any new fields you add must have json tags for the fields to be serialized.

// GreetingSpec defines the desired state of Greeting.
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

// GreetingStatus defines the observed state of Greeting.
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
// +kubebuilder:printcolumn:name="Recipient",type=string,JSONPath=`.spec.recipientName`
// +kubebuilder:printcolumn:name="Message",type=string,JSONPath=`.spec.message`
// +kubebuilder:printcolumn:name="Ready",type=boolean,JSONPath=`.status.ready`
// +kubebuilder:printcolumn:name="ConfigMap",type=string,JSONPath=`.status.configMapName`
// +kubebuilder:printcolumn:name="Age",type="date",JSONPath=".metadata.creationTimestamp"

// Greeting is the Schema for the greetings API.
type Greeting struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`

	Spec   GreetingSpec   `json:"spec,omitempty"`
	Status GreetingStatus `json:"status,omitempty"`
}

// +kubebuilder:object:root=true

// GreetingList contains a list of Greeting.
type GreetingList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	Items           []Greeting `json:"items"`
}

func init() {
	SchemeBuilder.Register(&Greeting{}, &GreetingList{})
}
