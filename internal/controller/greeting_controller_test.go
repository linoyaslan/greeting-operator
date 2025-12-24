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
	"context"
	"time"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/types"
	"sigs.k8s.io/controller-runtime/pkg/reconcile"

	greetingv1alpha1 "github.com/greeting-operator/api/v1alpha1"
)

var _ = Describe("Greeting Controller", func() {
	Context("When creating a Greeting resource", func() {
		const resourceName = "test-greeting"
		const namespace = "default"

		ctx := context.Background()

		typeNamespacedName := types.NamespacedName{
			Name:      resourceName,
			Namespace: namespace,
		}

		AfterEach(func() {
			// Clean up the Greeting resource
			resource := &greetingv1alpha1.Greeting{}
			err := k8sClient.Get(ctx, typeNamespacedName, resource)
			if err == nil {
				By("Cleanup the Greeting resource")
				Expect(k8sClient.Delete(ctx, resource)).To(Succeed())
			}

			// Clean up the ConfigMap if it still exists
			configMap := &corev1.ConfigMap{}
			configMapName := types.NamespacedName{
				Name:      resourceName + "-configmap",
				Namespace: namespace,
			}
			err = k8sClient.Get(ctx, configMapName, configMap)
			if err == nil {
				Expect(k8sClient.Delete(ctx, configMap)).To(Succeed())
			}
		})

		It("should create a ConfigMap with default message", func() {
			By("Creating a Greeting with only recipientName")
			greeting := &greetingv1alpha1.Greeting{
				ObjectMeta: metav1.ObjectMeta{
					Name:      resourceName,
					Namespace: namespace,
				},
				Spec: greetingv1alpha1.GreetingSpec{
					RecipientName: "World",
					// Message omitted, should default to "Hello"
				},
			}
			Expect(k8sClient.Create(ctx, greeting)).To(Succeed())

			By("Reconciling the created resource")
			controllerReconciler := &GreetingReconciler{
				Client: k8sClient,
				Scheme: k8sClient.Scheme(),
			}

			_, err := controllerReconciler.Reconcile(ctx, reconcile.Request{
				NamespacedName: typeNamespacedName,
			})
			Expect(err).NotTo(HaveOccurred())

			By("Verifying the ConfigMap was created")
			configMap := &corev1.ConfigMap{}
			configMapName := types.NamespacedName{
				Name:      resourceName + "-configmap",
				Namespace: namespace,
			}
			Eventually(func() error {
				return k8sClient.Get(ctx, configMapName, configMap)
			}, time.Second*10, time.Millisecond*250).Should(Succeed())

			By("Verifying the ConfigMap contains the correct greeting")
			Expect(configMap.Data).To(HaveKey("greeting"))
			Expect(configMap.Data["greeting"]).To(Equal("Hello, World!"))

			By("Verifying the ConfigMap has owner reference")
			Expect(configMap.OwnerReferences).To(HaveLen(1))
			Expect(configMap.OwnerReferences[0].Name).To(Equal(resourceName))
			Expect(configMap.OwnerReferences[0].Kind).To(Equal("Greeting"))

			By("Verifying the Greeting status is updated")
			updatedGreeting := &greetingv1alpha1.Greeting{}
			Eventually(func() bool {
				err := k8sClient.Get(ctx, typeNamespacedName, updatedGreeting)
				if err != nil {
					return false
				}
				return updatedGreeting.Status.Ready
			}, time.Second*10, time.Millisecond*250).Should(BeTrue())

			Expect(updatedGreeting.Status.ConfigMapName).To(Equal(resourceName + "-configmap"))
			Expect(updatedGreeting.Status.Ready).To(BeTrue())
			Expect(updatedGreeting.Status.LastUpdated.Time).NotTo(BeZero())
		})

		It("should create a ConfigMap with custom message", func() {
			By("Creating a Greeting with custom message")
			greeting := &greetingv1alpha1.Greeting{
				ObjectMeta: metav1.ObjectMeta{
					Name:      resourceName,
					Namespace: namespace,
				},
				Spec: greetingv1alpha1.GreetingSpec{
					RecipientName: "Alice",
					Message:       "Welcome",
				},
			}
			Expect(k8sClient.Create(ctx, greeting)).To(Succeed())

			By("Reconciling the created resource")
			controllerReconciler := &GreetingReconciler{
				Client: k8sClient,
				Scheme: k8sClient.Scheme(),
			}

			_, err := controllerReconciler.Reconcile(ctx, reconcile.Request{
				NamespacedName: typeNamespacedName,
			})
			Expect(err).NotTo(HaveOccurred())

			By("Verifying the ConfigMap contains the custom greeting")
			configMap := &corev1.ConfigMap{}
			configMapName := types.NamespacedName{
				Name:      resourceName + "-configmap",
				Namespace: namespace,
			}
			Eventually(func() error {
				return k8sClient.Get(ctx, configMapName, configMap)
			}, time.Second*10, time.Millisecond*250).Should(Succeed())

			Expect(configMap.Data["greeting"]).To(Equal("Welcome, Alice!"))
		})
	})

	Context("When updating a Greeting resource", func() {
		const resourceName = "test-greeting-update"
		const namespace = "default"

		ctx := context.Background()

		typeNamespacedName := types.NamespacedName{
			Name:      resourceName,
			Namespace: namespace,
		}

		AfterEach(func() {
			resource := &greetingv1alpha1.Greeting{}
			err := k8sClient.Get(ctx, typeNamespacedName, resource)
			if err == nil {
				Expect(k8sClient.Delete(ctx, resource)).To(Succeed())
			}

			configMap := &corev1.ConfigMap{}
			configMapName := types.NamespacedName{
				Name:      resourceName + "-configmap",
				Namespace: namespace,
			}
			err = k8sClient.Get(ctx, configMapName, configMap)
			if err == nil {
				Expect(k8sClient.Delete(ctx, configMap)).To(Succeed())
			}
		})

		It("should update the ConfigMap when spec changes", func() {
			By("Creating a Greeting")
			greeting := &greetingv1alpha1.Greeting{
				ObjectMeta: metav1.ObjectMeta{
					Name:      resourceName,
					Namespace: namespace,
				},
				Spec: greetingv1alpha1.GreetingSpec{
					RecipientName: "Bob",
					Message:       "Hi",
				},
			}
			Expect(k8sClient.Create(ctx, greeting)).To(Succeed())

			By("Reconciling the created resource")
			controllerReconciler := &GreetingReconciler{
				Client: k8sClient,
				Scheme: k8sClient.Scheme(),
			}

			_, err := controllerReconciler.Reconcile(ctx, reconcile.Request{
				NamespacedName: typeNamespacedName,
			})
			Expect(err).NotTo(HaveOccurred())

			By("Verifying initial ConfigMap content")
			configMap := &corev1.ConfigMap{}
			configMapName := types.NamespacedName{
				Name:      resourceName + "-configmap",
				Namespace: namespace,
			}
			Eventually(func() error {
				return k8sClient.Get(ctx, configMapName, configMap)
			}, time.Second*10, time.Millisecond*250).Should(Succeed())
			Expect(configMap.Data["greeting"]).To(Equal("Hi, Bob!"))

			By("Updating the Greeting spec")
			updatedGreeting := &greetingv1alpha1.Greeting{}
			Expect(k8sClient.Get(ctx, typeNamespacedName, updatedGreeting)).To(Succeed())
			updatedGreeting.Spec.RecipientName = "Charlie"
			updatedGreeting.Spec.Message = "Greetings"
			Expect(k8sClient.Update(ctx, updatedGreeting)).To(Succeed())

			By("Reconciling after update")
			_, err = controllerReconciler.Reconcile(ctx, reconcile.Request{
				NamespacedName: typeNamespacedName,
			})
			Expect(err).NotTo(HaveOccurred())

			By("Verifying ConfigMap was updated")
			Eventually(func() string {
				err := k8sClient.Get(ctx, configMapName, configMap)
				if err != nil {
					return ""
				}
				return configMap.Data["greeting"]
			}, time.Second*10, time.Millisecond*250).Should(Equal("Greetings, Charlie!"))
		})
	})

	Context("When ConfigMap is deleted (self-healing)", func() {
		const resourceName = "test-greeting-healing"
		const namespace = "default"

		ctx := context.Background()

		typeNamespacedName := types.NamespacedName{
			Name:      resourceName,
			Namespace: namespace,
		}

		AfterEach(func() {
			resource := &greetingv1alpha1.Greeting{}
			err := k8sClient.Get(ctx, typeNamespacedName, resource)
			if err == nil {
				Expect(k8sClient.Delete(ctx, resource)).To(Succeed())
			}

			configMap := &corev1.ConfigMap{}
			configMapName := types.NamespacedName{
				Name:      resourceName + "-configmap",
				Namespace: namespace,
			}
			err = k8sClient.Get(ctx, configMapName, configMap)
			if err == nil {
				Expect(k8sClient.Delete(ctx, configMap)).To(Succeed())
			}
		})

		It("should recreate ConfigMap when deleted manually", func() {
			By("Creating a Greeting")
			greeting := &greetingv1alpha1.Greeting{
				ObjectMeta: metav1.ObjectMeta{
					Name:      resourceName,
					Namespace: namespace,
				},
				Spec: greetingv1alpha1.GreetingSpec{
					RecipientName: "TestUser",
					Message:       "Hello",
				},
			}
			Expect(k8sClient.Create(ctx, greeting)).To(Succeed())

			By("Reconciling to create ConfigMap")
			controllerReconciler := &GreetingReconciler{
				Client: k8sClient,
				Scheme: k8sClient.Scheme(),
			}

			_, err := controllerReconciler.Reconcile(ctx, reconcile.Request{
				NamespacedName: typeNamespacedName,
			})
			Expect(err).NotTo(HaveOccurred())

			By("Verifying ConfigMap exists")
			configMap := &corev1.ConfigMap{}
			configMapName := types.NamespacedName{
				Name:      resourceName + "-configmap",
				Namespace: namespace,
			}
			Eventually(func() error {
				return k8sClient.Get(ctx, configMapName, configMap)
			}, time.Second*10, time.Millisecond*250).Should(Succeed())

			By("Manually deleting the ConfigMap")
			Expect(k8sClient.Delete(ctx, configMap)).To(Succeed())

			By("Verifying ConfigMap is deleted")
			Eventually(func() bool {
				err := k8sClient.Get(ctx, configMapName, configMap)
				return errors.IsNotFound(err)
			}, time.Second*10, time.Millisecond*250).Should(BeTrue())

			By("Reconciling to trigger self-healing")
			_, err = controllerReconciler.Reconcile(ctx, reconcile.Request{
				NamespacedName: typeNamespacedName,
			})
			Expect(err).NotTo(HaveOccurred())

			By("Verifying ConfigMap is recreated")
			Eventually(func() error {
				return k8sClient.Get(ctx, configMapName, configMap)
			}, time.Second*10, time.Millisecond*250).Should(Succeed())

			Expect(configMap.Data["greeting"]).To(Equal("Hello, TestUser!"))
		})
	})

	Context("When Greeting is deleted", func() {
		const resourceName = "test-greeting-delete"
		const namespace = "default"

		ctx := context.Background()

		typeNamespacedName := types.NamespacedName{
			Name:      resourceName,
			Namespace: namespace,
		}

		It("should handle deletion gracefully", func() {
			By("Creating a Greeting")
			greeting := &greetingv1alpha1.Greeting{
				ObjectMeta: metav1.ObjectMeta{
					Name:      resourceName,
					Namespace: namespace,
				},
				Spec: greetingv1alpha1.GreetingSpec{
					RecipientName: "DeleteTest",
					Message:       "Goodbye",
				},
			}
			Expect(k8sClient.Create(ctx, greeting)).To(Succeed())

			By("Reconciling to create ConfigMap")
			controllerReconciler := &GreetingReconciler{
				Client: k8sClient,
				Scheme: k8sClient.Scheme(),
			}

			_, err := controllerReconciler.Reconcile(ctx, reconcile.Request{
				NamespacedName: typeNamespacedName,
			})
			Expect(err).NotTo(HaveOccurred())

			By("Deleting the Greeting")
			Expect(k8sClient.Delete(ctx, greeting)).To(Succeed())

			By("Reconciling after deletion")
			_, err = controllerReconciler.Reconcile(ctx, reconcile.Request{
				NamespacedName: typeNamespacedName,
			})
			Expect(err).NotTo(HaveOccurred())

			By("Verifying Greeting is gone")
			Eventually(func() bool {
				err := k8sClient.Get(ctx, typeNamespacedName, &greetingv1alpha1.Greeting{})
				return errors.IsNotFound(err)
			}, time.Second*10, time.Millisecond*250).Should(BeTrue())

			// Note: ConfigMap cleanup is handled by Kubernetes garbage collection via owner reference
			// We don't need to verify it here as it's a Kubernetes built-in feature
		})
	})

	Context("When reconciling idempotently", func() {
		const resourceName = "test-greeting-idempotent"
		const namespace = "default"

		ctx := context.Background()

		typeNamespacedName := types.NamespacedName{
			Name:      resourceName,
			Namespace: namespace,
		}

		AfterEach(func() {
			resource := &greetingv1alpha1.Greeting{}
			err := k8sClient.Get(ctx, typeNamespacedName, resource)
			if err == nil {
				Expect(k8sClient.Delete(ctx, resource)).To(Succeed())
			}

			configMap := &corev1.ConfigMap{}
			configMapName := types.NamespacedName{
				Name:      resourceName + "-configmap",
				Namespace: namespace,
			}
			err = k8sClient.Get(ctx, configMapName, configMap)
			if err == nil {
				Expect(k8sClient.Delete(ctx, configMap)).To(Succeed())
			}
		})

		It("should not make unnecessary updates when ConfigMap is in desired state", func() {
			By("Creating a Greeting")
			greeting := &greetingv1alpha1.Greeting{
				ObjectMeta: metav1.ObjectMeta{
					Name:      resourceName,
					Namespace: namespace,
				},
				Spec: greetingv1alpha1.GreetingSpec{
					RecipientName: "IdempotentTest",
					Message:       "Hello",
				},
			}
			Expect(k8sClient.Create(ctx, greeting)).To(Succeed())

			By("Reconciling the created resource")
			controllerReconciler := &GreetingReconciler{
				Client: k8sClient,
				Scheme: k8sClient.Scheme(),
			}

			_, err := controllerReconciler.Reconcile(ctx, reconcile.Request{
				NamespacedName: typeNamespacedName,
			})
			Expect(err).NotTo(HaveOccurred())

			By("Verifying ConfigMap was created")
			configMap := &corev1.ConfigMap{}
			configMapName := types.NamespacedName{
				Name:      resourceName + "-configmap",
				Namespace: namespace,
			}
			Eventually(func() error {
				return k8sClient.Get(ctx, configMapName, configMap)
			}, time.Second*10, time.Millisecond*250).Should(Succeed())

			By("Recording ConfigMap and Greeting resource versions")
			initialConfigMapVersion := configMap.ResourceVersion
			initialGreetingStatus := &greetingv1alpha1.Greeting{}
			Expect(k8sClient.Get(ctx, typeNamespacedName, initialGreetingStatus)).To(Succeed())
			initialStatusVersion := initialGreetingStatus.ResourceVersion
			initialLastUpdated := initialGreetingStatus.Status.LastUpdated

			By("Reconciling again without any changes")
			time.Sleep(time.Second * 2) // Give some time to ensure timestamps would differ if updated
			_, err = controllerReconciler.Reconcile(ctx, reconcile.Request{
				NamespacedName: typeNamespacedName,
			})
			Expect(err).NotTo(HaveOccurred())

			By("Verifying ConfigMap was NOT updated (same resource version)")
			updatedConfigMap := &corev1.ConfigMap{}
			Expect(k8sClient.Get(ctx, configMapName, updatedConfigMap)).To(Succeed())
			Expect(updatedConfigMap.ResourceVersion).To(Equal(initialConfigMapVersion),
				"ConfigMap should not be updated when already in desired state")

			By("Verifying Greeting status was NOT updated (idempotent behavior)")
			updatedGreeting := &greetingv1alpha1.Greeting{}
			Expect(k8sClient.Get(ctx, typeNamespacedName, updatedGreeting)).To(Succeed())
			// Status should NOT be updated when ConfigMap is unchanged (per spec requirement)
			Expect(updatedGreeting.ResourceVersion).To(Equal(initialStatusVersion),
				"Status should not be updated when ConfigMap is unchanged (idempotency)")
			Expect(updatedGreeting.Status.LastUpdated).To(Equal(initialLastUpdated),
				"LastUpdated timestamp should not change when ConfigMap is unchanged")
		})
	})

	Context("When verifying ConfigMap labels", func() {
		const resourceName = "test-greeting-labels"
		const namespace = "default"

		ctx := context.Background()

		typeNamespacedName := types.NamespacedName{
			Name:      resourceName,
			Namespace: namespace,
		}

		AfterEach(func() {
			resource := &greetingv1alpha1.Greeting{}
			err := k8sClient.Get(ctx, typeNamespacedName, resource)
			if err == nil {
				Expect(k8sClient.Delete(ctx, resource)).To(Succeed())
			}

			configMap := &corev1.ConfigMap{}
			configMapName := types.NamespacedName{
				Name:      resourceName + "-configmap",
				Namespace: namespace,
			}
			err = k8sClient.Get(ctx, configMapName, configMap)
			if err == nil {
				Expect(k8sClient.Delete(ctx, configMap)).To(Succeed())
			}
		})

		It("should create ConfigMap with correct labels", func() {
			By("Creating a Greeting")
			greeting := &greetingv1alpha1.Greeting{
				ObjectMeta: metav1.ObjectMeta{
					Name:      resourceName,
					Namespace: namespace,
				},
				Spec: greetingv1alpha1.GreetingSpec{
					RecipientName: "LabelTest",
					Message:       "Hello",
				},
			}
			Expect(k8sClient.Create(ctx, greeting)).To(Succeed())

			By("Reconciling the created resource")
			controllerReconciler := &GreetingReconciler{
				Client: k8sClient,
				Scheme: k8sClient.Scheme(),
			}

			_, err := controllerReconciler.Reconcile(ctx, reconcile.Request{
				NamespacedName: typeNamespacedName,
			})
			Expect(err).NotTo(HaveOccurred())

			By("Verifying ConfigMap has the expected labels")
			configMap := &corev1.ConfigMap{}
			configMapName := types.NamespacedName{
				Name:      resourceName + "-configmap",
				Namespace: namespace,
			}
			Eventually(func() error {
				return k8sClient.Get(ctx, configMapName, configMap)
			}, time.Second*10, time.Millisecond*250).Should(Succeed())

			Expect(configMap.Labels).To(HaveKey("app.kubernetes.io/managed-by"))
			Expect(configMap.Labels["app.kubernetes.io/managed-by"]).To(Equal("greeting-operator"))

			Expect(configMap.Labels).To(HaveKey("greeting.example.com/greeting-name"))
			Expect(configMap.Labels["greeting.example.com/greeting-name"]).To(Equal(resourceName))
		})
	})
})
