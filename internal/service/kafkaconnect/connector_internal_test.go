// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package kafkaconnect

import (
	"strings"
	"testing"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/kafkaconnect"
	awstypes "github.com/aws/aws-sdk-go-v2/service/kafkaconnect/types"
)

func TestConnectorOperationError(t *testing.T) {
	t.Parallel()

	testCases := map[string]struct {
		output *kafkaconnect.DescribeConnectorOperationOutput
		want   []string
	}{
		"update failed with error info": {
			output: &kafkaconnect.DescribeConnectorOperationOutput{
				ConnectorOperationState: awstypes.ConnectorOperationStateUpdateFailed,
				ErrorInfo: &awstypes.StateDescription{
					Code:    aws.String("KafkaConnect.InternalServerError"),
					Message: aws.String("plugin failed health check"),
				},
				OperationSteps: []awstypes.ConnectorOperationStep{
					{StepType: awstypes.ConnectorOperationStepTypeInitializeUpdate, StepState: awstypes.ConnectorOperationStepStateCompleted},
					{StepType: awstypes.ConnectorOperationStepTypeUpdateConnectorConfiguration, StepState: awstypes.ConnectorOperationStepStateFailed},
				},
			},
			want: []string{
				"KafkaConnect.InternalServerError: plugin failed health check",
				"INITIALIZE_UPDATE=COMPLETED",
				"UPDATE_CONNECTOR_CONFIGURATION=FAILED",
			},
		},
		"rollback complete without error info": {
			output: &kafkaconnect.DescribeConnectorOperationOutput{
				ConnectorOperationState: awstypes.ConnectorOperationStateRollbackComplete,
			},
			want: []string{"unknown error"},
		},
		"rollback failed": {
			output: &kafkaconnect.DescribeConnectorOperationOutput{
				ConnectorOperationState: awstypes.ConnectorOperationStateRollbackFailed,
				ErrorInfo: &awstypes.StateDescription{
					Code:    aws.String("KafkaConnect.ResourceNotFoundException"),
					Message: aws.String("plugin not found"),
				},
			},
			want: []string{"KafkaConnect.ResourceNotFoundException: plugin not found"},
		},
	}

	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			err := connectorOperationError("arn:aws:kafkaconnect:us-east-1:123456789012:connector-operation/test/abc", tc.output)

			if err == nil {
				t.Fatal("expected a non-nil error")
			}

			for _, want := range tc.want {
				if !strings.Contains(err.Error(), want) {
					t.Errorf("error %q does not contain %q", err.Error(), want)
				}
			}
		})
	}
}
