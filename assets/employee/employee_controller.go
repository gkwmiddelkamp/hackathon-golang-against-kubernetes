/*
Copyright 2026.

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

package custom

import (
	"context"
	"fmt"

	appsv1 "k8s.io/api/apps/v1"
	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	logf "sigs.k8s.io/controller-runtime/pkg/log"

	customv1alpha1 "hackathon.previder.io/myoperator/api/custom/v1alpha1"
)

// EmployeeReconciler reconciles a Employee object
type EmployeeReconciler struct {
	client.Client
	Scheme *runtime.Scheme
}

// +kubebuilder:rbac:groups=custom.hackathon.previder.io,resources=employees,verbs=get;list;watch;create;update;patch;delete
// +kubebuilder:rbac:groups=custom.hackathon.previder.io,resources=employees/status,verbs=get;update;patch
// +kubebuilder:rbac:groups=custom.hackathon.previder.io,resources=employees/finalizers,verbs=update
// +kubebuilder:rbac:groups=apps,resources=deployments,verbs=get;list;watch;create;update;patch;delete

// Reconcile is part of the main kubernetes reconciliation loop which aims to
// move the current state of the cluster closer to the desired state.
func (r *EmployeeReconciler) Reconcile(ctx context.Context, req ctrl.Request) (ctrl.Result, error) {
	log := logf.FromContext(ctx)

	employee := &customv1alpha1.Employee{}
	if err := r.Get(ctx, req.NamespacedName, employee); err != nil {
		return ctrl.Result{}, client.IgnoreNotFound(err)
	}

	deploymentName := fmt.Sprintf("employee-%s", employee.ObjectMeta.Name)

	if !employee.DeletionTimestamp.IsZero() {
		log.Info("Employee is being deleted, cleaning up deployment", "deploymentName", deploymentName)
		return ctrl.Result{}, r.deleteDeployment(ctx, deploymentName, req.Namespace)
	}

	existingDeployment := &appsv1.Deployment{}
	err := r.Get(ctx, client.ObjectKey{Name: deploymentName, Namespace: req.Namespace}, existingDeployment)

	if err != nil && !errors.IsNotFound(err) {
		return ctrl.Result{}, err
	}

	log.Info("Creating deployment for employee", "deploymentName", deploymentName)
	deployment := r.buildDeployment(deploymentName, req.Namespace, employee)
	if err != nil {
		if err := r.Create(ctx, deployment); err != nil {
			log.Error(err, "Failed to create deployment", "deploymentName", deploymentName)
			return ctrl.Result{}, err
		}
	} else {
		if err := r.Update(ctx, deployment); err != nil {
			log.Error(err, "Failed to update deployment", "deploymentName", deploymentName)
			return ctrl.Result{}, err
		}
	}

	log.Info("Deployment created successfully", "deploymentName", deploymentName)
	return ctrl.Result{}, nil
}

func (r *EmployeeReconciler) buildDeployment(deploymentName, namespace string, employee *customv1alpha1.Employee) *appsv1.Deployment {
	replicas := int32(1)
	if employee.Spec.Important {
		replicas = int32(2)
	}
	deployment := &appsv1.Deployment{
		ObjectMeta: metav1.ObjectMeta{
			Name:      deploymentName,
			Namespace: namespace,
			// OwnerReference ties the Deployment lifecycle to the Employee.
			// When the Employee is deleted, Kubernetes will also delete the Deployment automatically.
			OwnerReferences: []metav1.OwnerReference{
				*metav1.NewControllerRef(employee, customv1alpha1.GroupVersion.WithKind("Employee")),
			},
		},
		Spec: appsv1.DeploymentSpec{
			Replicas: &replicas,
			Selector: &metav1.LabelSelector{
				MatchLabels: map[string]string{
					"app": deploymentName,
				},
			},
			Template: corev1.PodTemplateSpec{
				ObjectMeta: metav1.ObjectMeta{
					Labels: map[string]string{
						"app": deploymentName,
					},
				},
				Spec: corev1.PodSpec{
					Containers: []corev1.Container{
						{
							Name:  "nginx",
							Image: "registry-proxy.previder.io/dockerhub/nginx:latest",
						},
					},
				},
			},
		},
	}
	return deployment
}

func (r *EmployeeReconciler) deleteDeployment(ctx context.Context, deploymentName, namespace string) error {
	log := logf.FromContext(ctx)
	deployment := &appsv1.Deployment{}
	err := r.Get(ctx, client.ObjectKey{Name: deploymentName, Namespace: namespace}, deployment)
	if errors.IsNotFound(err) {
		log.Info("Deployment has been deleted", deploymentName)
		return nil // already gone, nothing to do
	}
	if err != nil {
		return err
	}
	log.Info("Deployment will been deleted", deploymentName)
	return r.Delete(ctx, deployment)
}

// SetupWithManager sets up the controller with the Manager.
func (r *EmployeeReconciler) SetupWithManager(mgr ctrl.Manager) error {
	return ctrl.NewControllerManagedBy(mgr).
		For(&customv1alpha1.Employee{}).
		Named("custom-employee").
		Complete(r)
}
