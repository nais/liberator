package nais_io_v1

// AuthorizationPolicy controls which workloads may get Nais tokens with this application as audience.
// When omitted, no workload may get such tokens.
type AuthorizationPolicy struct {
	// AllowAll allows every workload to get Nais tokens.
	// To give roles to a workload, use `.spec.authorizationPolicy.teams[].workloads[]`.
	// +nais:doc:Default="false"
	// +optional
	AllowAll bool `json:"allowAll,omitempty"`

	// Teams groups rules by team.
	// +listType=map
	// +listMapKey=name
	// +optional
	Teams []AuthorizationPolicyTeam `json:"teams,omitempty"`
}

// +kubebuilder:validation:AtLeastOneOf=allowAll;workloads
type AuthorizationPolicyTeam struct {
	// Name is the workloads' team.
	// +kubebuilder:validation:MinLength=1
	// +kubebuilder:validation:MaxLength=63
	// +kubebuilder:validation:Pattern=`^[a-z]([-a-z0-9]*[a-z0-9])?$`
	Name string `json:"name"`
	// AllowAll allows every workload in the team to get Nais tokens.
	// To give roles to a workload, use `.spec.authorizationPolicy.teams[].workloads[]`.
	// +nais:doc:Default="false"
	// +optional
	AllowAll bool `json:"allowAll,omitempty"`
	// +listType=map
	// +listMapKey=name
	// +kubebuilder:validation:MinItems=1
	// +optional
	Workloads []AuthorizationPolicyWorkload `json:"workloads,omitempty"`
}

type AuthorizationPolicyWorkload struct {
	// Name is the workload's name.
	// +kubebuilder:validation:MinLength=1
	// +kubebuilder:validation:MaxLength=253
	// +kubebuilder:validation:Pattern=`^[a-z]([-a-z0-9]*[a-z0-9])?$`
	Name string `json:"name"`
	// Roles are added to Nais tokens issued to the workload targeting this application.
	// +listType=set
	// +optional
	Roles []AuthorizationPolicyRole `json:"roles,omitempty"`
}

// +kubebuilder:validation:MaxLength=255
// +kubebuilder:validation:Pattern=`^[a-z](?:[a-z0-9_./-]*[a-z0-9])?$`
type AuthorizationPolicyRole = string
