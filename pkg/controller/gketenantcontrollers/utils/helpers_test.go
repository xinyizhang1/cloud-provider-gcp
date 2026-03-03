package utils

import (
	"regexp"
	"testing"

	v1 "github.com/GoogleCloudPlatform/gke-enterprise-mt/pkg/apis/providerconfig/v1"
	"github.com/stretchr/testify/assert"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

func TestValidateField(t *testing.T) {
	regex := regexp.MustCompile(`^[a-z]+$`)
	tests := []struct {
		name        string
		fieldName   string
		value       string
		pattern     *regexp.Regexp
		expectError bool
	}{
		{
			name:        "Valid Match",
			fieldName:   "testField",
			value:       "abc",
			pattern:     regex,
			expectError: false,
		},
		{
			name:        "Invalid Match",
			fieldName:   "testField",
			value:       "123",
			pattern:     regex,
			expectError: true,
		},
		{
			name:        "Empty Value",
			fieldName:   "testField",
			value:       "",
			pattern:     regex,
			expectError: false,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			err := ValidateField(tc.fieldName, tc.value, tc.pattern)
			if tc.expectError {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

func TestIsSupervisor(t *testing.T) {
	tests := []struct {
		name           string
		providerConfig *v1.ProviderConfig
		want           bool
	}{
		{
			name: "Supervisor Config",
			providerConfig: &v1.ProviderConfig{
				ObjectMeta: metav1.ObjectMeta{
					Labels: map[string]string{
						accessLevelLabelKey: "supervisor",
					},
				},
			},
			want: true,
		},
		{
			name: "Tenant Config",
			providerConfig: &v1.ProviderConfig{
				ObjectMeta: metav1.ObjectMeta{
					Labels: map[string]string{
						accessLevelLabelKey: "tenant",
					},
				},
			},
			want: false,
		},
		{
			name: "No Label",
			providerConfig: &v1.ProviderConfig{
				ObjectMeta: metav1.ObjectMeta{
					Labels: map[string]string{},
				},
			},
			want: false,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := IsSupervisor(tc.providerConfig)
			assert.Equal(t, tc.want, got)
		})
	}
}

func TestGetClusterCIDRsFromProviderConfig(t *testing.T) {
	tests := []struct {
		name          string
		pc            *v1.ProviderConfig
		expectedCIDRs string
	}{
		{
			name: "Single Pod Range",
			pc: &v1.ProviderConfig{
				Spec: v1.ProviderConfigSpec{
					NetworkConfig: v1.ProviderNetworkConfig{
						SubnetInfo: v1.ProviderConfigSubnetInfo{
							PodRanges: []v1.ProviderConfigSecondaryRange{
								{CIDR: "10.100.0.0/16"},
							},
						},
					},
				},
			},
			expectedCIDRs: "10.100.0.0/16",
		},
		{
			name: "Multiple Pod Ranges",
			pc: &v1.ProviderConfig{
				Spec: v1.ProviderConfigSpec{
					NetworkConfig: v1.ProviderNetworkConfig{
						SubnetInfo: v1.ProviderConfigSubnetInfo{
							PodRanges: []v1.ProviderConfigSecondaryRange{
								{CIDR: "10.100.0.0/16"},
								{CIDR: "fd00::/64"},
							},
						},
					},
				},
			},
			expectedCIDRs: "10.100.0.0/16,fd00::/64",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			cidrs := GetCIDRsFromProviderConfig(tc.pc)
			assert.Equal(t, tc.expectedCIDRs, cidrs)
		})
	}
}
