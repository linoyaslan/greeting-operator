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

package controller

import (
	"testing"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	greetingv1alpha1 "github.com/greeting-operator/api/v1alpha1"
)

// Test_FormatGreeting_DefaultMessage verifies that the default message "Hello" is used
// when the message field is empty.
func Test_FormatGreeting_DefaultMessage(t *testing.T) {
	greeting := &greetingv1alpha1.Greeting{
		ObjectMeta: metav1.ObjectMeta{
			Name:      "test-greeting",
			Namespace: "default",
		},
		Spec: greetingv1alpha1.GreetingSpec{
			RecipientName: "World",
			Message:       "", // Empty message, should use default "Hello"
		},
	}

	// Test package-level function
	result := formatGreeting(greeting)
	expected := "Hello, World!"

	if result != expected {
		t.Errorf("formatGreeting() with empty message = %v, want %v", result, expected)
	}
}

// Test_FormatGreeting_CustomMessage verifies that custom messages are properly formatted.
func Test_FormatGreeting_CustomMessage(t *testing.T) {
	greeting := &greetingv1alpha1.Greeting{
		ObjectMeta: metav1.ObjectMeta{
			Name:      "test-greeting",
			Namespace: "default",
		},
		Spec: greetingv1alpha1.GreetingSpec{
			RecipientName: "Alice",
			Message:       "Hi",
		},
	}

	// Test package-level function
	result := formatGreeting(greeting)
	expected := "Hi, Alice!"

	if result != expected {
		t.Errorf("formatGreeting() with custom message = %v, want %v", result, expected)
	}
}

// Test_FormatGreeting_VariousMessages tests various message and recipient combinations.
func Test_FormatGreeting_VariousMessages(t *testing.T) {
	tests := []struct {
		name          string
		message       string
		recipientName string
		expected      string
	}{
		{
			name:          "Welcome message",
			message:       "Welcome",
			recipientName: "Bob",
			expected:      "Welcome, Bob!",
		},
		{
			name:          "Greetings message",
			message:       "Greetings",
			recipientName: "Charlie",
			expected:      "Greetings, Charlie!",
		},
		{
			name:          "Good morning message",
			message:       "Good morning",
			recipientName: "Team",
			expected:      "Good morning, Team!",
		},
		{
			name:          "Empty defaults to Hello",
			message:       "",
			recipientName: "Everyone",
			expected:      "Hello, Everyone!",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			greeting := &greetingv1alpha1.Greeting{
				Spec: greetingv1alpha1.GreetingSpec{
					RecipientName: tt.recipientName,
					Message:       tt.message,
				},
			}

			// Test package-level function
			result := formatGreeting(greeting)
			if result != tt.expected {
				t.Errorf("formatGreeting() = %v, want %v", result, tt.expected)
			}
		})
	}
}

// Test_GenerateConfigMapName verifies that ConfigMap names are correctly generated
// from Greeting resource names.
func Test_GenerateConfigMapName(t *testing.T) {
	tests := []struct {
		name         string
		greetingName string
		expected     string
	}{
		{
			name:         "simple name",
			greetingName: "my-greeting",
			expected:     "my-greeting-configmap",
		},
		{
			name:         "name with namespace prefix",
			greetingName: "prod-greeting",
			expected:     "prod-greeting-configmap",
		},
		{
			name:         "short name",
			greetingName: "test",
			expected:     "test-configmap",
		},
		{
			name:         "name with numbers",
			greetingName: "greeting-123",
			expected:     "greeting-123-configmap",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Test package-level function (recommended)
			result := generateConfigMapName(tt.greetingName)
			if result != tt.expected {
				t.Errorf("generateConfigMapName() = %v, want %v", result, tt.expected)
			}
		})
	}
}
