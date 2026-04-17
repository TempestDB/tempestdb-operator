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

package v1alpha1

import (
	"k8s.io/apimachinery/pkg/api/resource"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

// EDIT THIS FILE!  THIS IS SCAFFOLDING FOR YOU TO OWN!
// NOTE: json tags are required.  Any new fields you add must have json tags for the fields to be serialized.

// TempestDBSpec defines the desired state of TempestDB.
type TempestDBSpec struct {
	// Engine specifies on which Database engine the temporary DB will run on
	Engine string `json:"engine"`
	// Version specifies the version of the Database engine to be used for the temporary DB
	Version string `json:"version,omitempty"`
	// CPU specifies the amount of CPU resources allocated to the temporary DB
	CPU resource.Quantity `json:"cpu,omitempty"`
	// Memory specifies the amount of Memory resources allocated to the temporary DB
	Memory resource.Quantity `json:"memory,omitempty"`
	// TTL specifies the time-to-live duration for the temporary DB
	TTL metav1.Duration `json:"ttl,omitempty"`
}

// TempestDBStatus defines the observed state of TempestDB.
type TempestDBStatus struct {
	CurrentState string `json:"currentState,omitempty"`
}

// TempestDBState defines the possible states of a TempestDB instance.
type TempestDBState string
const (
	// TempestDBStatePending indicates that the TempestDB instance is pending.
	TempestDBStatePending   TempestDBState = "Pending"
	// TempestDBStateRunning indicates that the TempestDB instance is running.
	TempestDBStateRunning   TempestDBState = "Running"
	// TempestDBStateFailed indicates that the TempestDB instance has failed.
	TempestDBStateFailed    TempestDBState = "Failed"
	// TempestDBStateCompleted indicates that the TempestDB instance has completed.
	TempestDBStateCompleted TempestDBState = "Completed"
)

// +kubebuilder:object:root=true
// +kubebuilder:subresource:status

// TempestDB is the Schema for the tempestdbs API.
type TempestDB struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`

	Spec   TempestDBSpec   `json:"spec,omitempty"`
	Status TempestDBStatus `json:"status,omitempty"`
}

// +kubebuilder:object:root=true

// TempestDBList contains a list of TempestDB.
type TempestDBList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	Items           []TempestDB `json:"items"`
}

func init() {
	SchemeBuilder.Register(&TempestDB{}, &TempestDBList{})
}
