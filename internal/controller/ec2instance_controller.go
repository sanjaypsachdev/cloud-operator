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
	"fmt"

	"k8s.io/apimachinery/pkg/runtime"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	logf "sigs.k8s.io/controller-runtime/pkg/log"

	computev1alpha1 "github.com/sanjaypsachdev/cloud-operator/api/v1alpha1"
)

// EC2instanceReconciler reconciles a EC2instance object
type EC2instanceReconciler struct {
	client.Client
	Scheme *runtime.Scheme
}

// +kubebuilder:rbac:groups=compute.aws.cloud.com,resources=ec2instances,verbs=get;list;watch;create;update;patch;delete
// +kubebuilder:rbac:groups=compute.aws.cloud.com,resources=ec2instances/status,verbs=get;update;patch
// +kubebuilder:rbac:groups=compute.aws.cloud.com,resources=ec2instances/finalizers,verbs=update

// Reconcile is part of the main kubernetes reconciliation loop which aims to
// move the current state of the cluster closer to the desired state.
// TODO(user): Modify the Reconcile function to compare the state specified by
// the EC2instance object against the actual cluster state, and then
// perform operations to make the cluster state reflect the state specified by
// the user.
//
// For more details, check Reconcile and its Result here:
// - https://pkg.go.dev/sigs.k8s.io/controller-runtime@v0.22.4/pkg/reconcile
func (r *EC2instanceReconciler) Reconcile(ctx context.Context, req ctrl.Request) (ctrl.Result, error) {
	l := logf.FromContext(ctx)

	// TODO(user): your logic here
	ec2instance := &computev1alpha1.EC2instance{}
	err := r.Get(ctx, req.NamespacedName, ec2instance)
	if err != nil {
		return ctrl.Result{}, err
	}
	l.Info("Reconciling EC2instance", "Name", ec2instance.Name)
	fmt.Println("I got a request for an ec2 instance in the namespace ", req.NamespacedName)
	fmt.Println("The ec2 instance name is ", ec2instance.Spec.InstanceName)
	fmt.Println("The ec2 instance type is ", ec2instance.Spec.InstanceType)
	fmt.Println("The ec2 instance image ID is ", ec2instance.Spec.ImageID)
	fmt.Println("The ec2 instance SSH key name is ", ec2instance.Spec.SshKeyName)
	fmt.Println("The ec2 instance subnet ID is ", ec2instance.Spec.SubnetID)
	fmt.Println("The ec2 instance tags are ", ec2instance.Spec.Tags)
	fmt.Println("The ec2 instance storage is ", ec2instance.Spec.Storage)
	fmt.Println("The ec2 instance additional storage is ", ec2instance.Spec.AdditionalStorage)
	l.Info("Reconciled EC2instance", "Name", ec2instance.Name)

	return ctrl.Result{}, nil
}

// SetupWithManager sets up the controller with the Manager.
func (r *EC2instanceReconciler) SetupWithManager(mgr ctrl.Manager) error {
	return ctrl.NewControllerManagedBy(mgr).
		For(&computev1alpha1.EC2instance{}).
		Named("ec2instance").
		Complete(r)
}
