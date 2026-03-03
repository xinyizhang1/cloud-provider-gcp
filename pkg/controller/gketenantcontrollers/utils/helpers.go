/*
Copyright 2026 The Kubernetes Authors.
*/

package utils

import (
	"fmt"
	"regexp"
	"strings"

	v1 "github.com/GoogleCloudPlatform/gke-enterprise-mt/pkg/apis/providerconfig/v1"
)

const accessLevelLabelKey = "tenancy.gke.io/access-level"
const supervisor = "supervisor"

// ValidateField validates a string value against a given regular expression pattern.
func ValidateField(name, value string, pattern *regexp.Regexp) error {
	if value != "" && !pattern.MatchString(value) {
		return fmt.Errorf("invalid %s format: %s", name, value)
	}
	return nil
}

// IsSupervisor returns true if the ProviderConfig is labeled as a supervisor.
func IsSupervisor(pc *v1.ProviderConfig) bool {
	return pc.Labels[accessLevelLabelKey] == supervisor
}

// GetCIDRsFromProviderConfig returns a comma-separated list of CIDRs from the given ProviderConfig.
func GetCIDRsFromProviderConfig(pc *v1.ProviderConfig) string {
	var cidrs []string
	for _, podRange := range pc.Spec.NetworkConfig.SubnetInfo.PodRanges {
		cidrs = append(cidrs, podRange.CIDR)
	}

	return strings.Join(cidrs, ",")
}
