package env

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestGetDeployEnv(t *testing.T) {
	assert.Equal(t, GetDeployEnv(LocalMode), "local")
	assert.Equal(t, GetDeployEnv(DevMode), "dev")
	assert.Equal(t, GetDeployEnv(TestMode), "test")
	assert.Equal(t, GetDeployEnv(PreMode), "pre")
	assert.Equal(t, GetDeployEnv(ProdMode), "prod")
	assert.Equal(t, GetDeployEnv(SaasTestMode), "saas-test")
	assert.Equal(t, GetDeployEnv(SaasProdMode), "saas-prod")
}
