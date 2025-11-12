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

package v1

import (
	"encoding/json"

	apipgc "github.com/wso2/api-platform/gateway/gateway-controller/pkg/api/generated"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

// APIConfigurationWrapper wraps the external APIConfiguration type to add deep copy support
// +kubebuilder:object:generate=true
type APIConfigurationWrapper struct {
	apipgc.APIConfiguration `json:",inline"`
}

// DeepCopyInto copies the receiver into out. in must be non-nil.
func (in *APIConfigurationWrapper) DeepCopyInto(out *APIConfigurationWrapper) {
	// Marshal and unmarshal to perform deep copy
	data, err := json.Marshal(&in.APIConfiguration)
	if err != nil {
		panic(err)
	}
	if err := json.Unmarshal(data, &out.APIConfiguration); err != nil {
		panic(err)
	}
}

// DeepCopy creates a deep copy of the APIConfigurationWrapper.
func (in *APIConfigurationWrapper) DeepCopy() *APIConfigurationWrapper {
	if in == nil {
		return nil
	}
	out := new(APIConfigurationWrapper)
	in.DeepCopyInto(out)
	return out
}

// EDIT THIS FILE!  THIS IS SCAFFOLDING FOR YOU TO OWN!
// NOTE: json tags are required.  Any new fields you add must have json tags for the fields to be serialized.

// APIConfigurationSpec defines the desired state of APIConfiguration
type APIConfigurationSpec struct {
	// INSERT ADDITIONAL SPEC FIELDS - desired state of cluster
	// Important: Run "make" to regenerate code after modifying this file

	// APIConfiguration contains the API configuration from the gateway controller
	APIConfiguration *APIConfigurationWrapper `json:"apiConfiguration,omitempty"`
}

// APIConfigurationStatus defines the observed state of APIConfiguration
type APIConfigurationStatus struct {
	// INSERT ADDITIONAL STATUS FIELD - define observed state of cluster
	// Important: Run "make" to regenerate code after modifying this file
}

//+kubebuilder:object:root=true
//+kubebuilder:subresource:status

// APIConfiguration is the Schema for the apiconfigurations API
type APIConfiguration struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`

	Spec   APIConfigurationSpec   `json:"spec,omitempty"`
	Status APIConfigurationStatus `json:"status,omitempty"`
}

//+kubebuilder:object:root=true

// APIConfigurationList contains a list of APIConfiguration
type APIConfigurationList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	Items           []APIConfiguration `json:"items"`
}

func init() {
	SchemeBuilder.Register(&APIConfiguration{}, &APIConfigurationList{})
}
