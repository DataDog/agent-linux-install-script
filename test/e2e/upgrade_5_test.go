// Unless explicitly stated otherwise all files in this repository are licensed
// under the Apache License Version 2.0.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2016-present Datadog, Inc.

package e2e

import (
	"fmt"
	"testing"

	"github.com/DataDog/datadog-agent/test/new-e2e/pkg/e2e"
	awshost "github.com/DataDog/datadog-agent/test/new-e2e/pkg/provisioners/aws/host"
)

type upgrade5TestSuite struct {
	linuxInstallerTestSuite
}

func TestUpgrade5Suite(t *testing.T) {
	if flavor != "datadog-agent" {
		t.Skipf("%s not supported on Agent 5", flavor)
	}
	if majorVersionUnderTest() == 6 {
		t.Skip("upgrading from Agent 5 to Agent 7 is out of scope when testing Agent 6")
	}
	stackName := fmt.Sprintf("upgrade5-%s-%s-%s", flavor, platform, getenv("CI_PIPELINE_ID", "dev"))
	t.Run(stackName, func(t *testing.T) {
		t.Logf("We will upgrade 5 %s with install_script on %s", flavor, platform)
		testSuite := &upgrade5TestSuite{}
		e2e.Run(t,
			testSuite,
			e2e.WithProvisioner(awshost.ProvisionerNoAgentNoFakeIntake(awshost.WithEC2InstanceOptions(getEC2Options(t)...))),
			e2e.WithStackName(stackName),
		)
	})
}

func (s *upgrade5TestSuite) TestUpgrade5() {

	// Installation
	s.InstallAgent(5)
	s.InstallAgent(7)

	s.assertInstallScript(true)

	s.addExtraIntegration()

	s.uninstall()

	s.assertUninstall()

	s.purge()

	s.assertPurge()
}
