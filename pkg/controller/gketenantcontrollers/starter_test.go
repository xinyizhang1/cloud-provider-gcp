/*
Copyright 2026 The Kubernetes Authors.
*/

package gketenantcontrollers

import (
	"testing"
	"time"

	v1 "github.com/GoogleCloudPlatform/gke-enterprise-mt/pkg/apis/providerconfig/v1"
	"github.com/stretchr/testify/assert"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/kubernetes/fake"
	"k8s.io/cloud-provider/app/config"
	controllermanagerapp "k8s.io/controller-manager/app"
)

func TestControllerNames(t *testing.T) {
	controllers := map[string]ControllerStartFunc{
		"ctrl-b": nil,
		"ctrl-a": nil,
		"ctrl-c": nil,
	}

	starter := NewControllersStarter(nil, nil, nil, nil, controllermanagerapp.ControllerContext{}, controllers)
	names := starter.ControllerNames()

	assert.Equal(t, []string{"ctrl-a", "ctrl-b", "ctrl-c"}, names)
}

func TestStartController_InvalidConfigDoesNotPanic(t *testing.T) {
	starter := NewControllersStarter(nil, fake.NewSimpleClientset(), nil, &config.CompletedConfig{}, controllermanagerapp.ControllerContext{}, nil)

	pc := &v1.ProviderConfig{
		ObjectMeta: metav1.ObjectMeta{
			Name: "test-pc",
		},
		Spec: v1.ProviderConfigSpec{
			NetworkConfig: v1.ProviderNetworkConfig{
				Network: "invalid-network", // This will cause validateConfig to fail
			},
		},
	}

	stopCh, err := starter.StartController(pc)
	assert.NoError(t, err)
	assert.NotNil(t, stopCh)

	// Close the channel to clean up the goroutine
	close(stopCh)

	// Wait a bit to ensure the goroutine finishes its early return path.
	time.Sleep(100 * time.Millisecond)
}
