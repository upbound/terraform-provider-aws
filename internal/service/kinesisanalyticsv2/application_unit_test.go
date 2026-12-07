// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package kinesisanalyticsv2

import (
	"testing"

	awstypes "github.com/aws/aws-sdk-go-v2/service/kinesisanalyticsv2/types"
	"github.com/google/go-cmp/cmp"
	"github.com/google/go-cmp/cmp/cmpopts"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

const systemRollbackConfigurationAttribute = "application_system_rollback_configuration"

func TestApplicationSystemRollbackConfigurationSchemaLeavesUnconfiguredApplicationsWithoutDiff(t *testing.T) {
	t.Parallel()

	applicationConfiguration := resourceApplication().SchemaMap()["application_configuration"].Elem.(*schema.Resource).Schema
	block, ok := applicationConfiguration[systemRollbackConfigurationAttribute]
	if !ok {
		t.Fatalf("attribute %q missing from application_configuration", systemRollbackConfigurationAttribute)
	}

	type args struct {
		attribute *schema.Schema
	}
	type want struct {
		Type                         schema.ValueType
		Optional, Computed, Required bool
		MaxItems                     int
	}
	cases := map[string]struct {
		args args
		want want
	}{
		"Block": {
			args: args{attribute: block},
			want: want{Type: schema.TypeList, Optional: true, Computed: true, MaxItems: 1},
		},
		"RollbackEnabled": {
			args: args{attribute: block.Elem.(*schema.Resource).Schema["rollback_enabled"]},
			want: want{Type: schema.TypeBool, Required: true},
		},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			got := want{
				Type:     tc.args.attribute.Type,
				Optional: tc.args.attribute.Optional,
				Computed: tc.args.attribute.Computed,
				Required: tc.args.attribute.Required,
				MaxItems: tc.args.attribute.MaxItems,
			}
			if diff := cmp.Diff(tc.want, got); diff != "" {
				t.Errorf("-want +got:\n%s", diff)
			}
		})
	}
}

func TestExpandApplicationSystemRollbackConfiguration(t *testing.T) {
	t.Parallel()

	type args struct {
		block []any
	}
	type want struct {
		Create *awstypes.ApplicationSystemRollbackConfiguration
		Update *awstypes.ApplicationSystemRollbackConfigurationUpdate
	}
	cases := map[string]struct {
		args args
		want want
	}{
		"Unset": {
			args: args{block: []any{}},
			want: want{},
		},
		"Enabled": {
			args: args{block: []any{map[string]any{"rollback_enabled": true}}},
			want: want{
				Create: &awstypes.ApplicationSystemRollbackConfiguration{RollbackEnabled: new(true)},
				Update: &awstypes.ApplicationSystemRollbackConfigurationUpdate{RollbackEnabledUpdate: new(true)},
			},
		},
		"DisabledIsSentExplicitly": {
			args: args{block: []any{map[string]any{"rollback_enabled": false}}},
			want: want{
				Create: &awstypes.ApplicationSystemRollbackConfiguration{RollbackEnabled: new(false)},
				Update: &awstypes.ApplicationSystemRollbackConfigurationUpdate{RollbackEnabledUpdate: new(false)},
			},
		},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			applicationConfiguration := []any{map[string]any{systemRollbackConfigurationAttribute: tc.args.block}}
			got := want{
				Create: expandApplicationConfiguration(applicationConfiguration).ApplicationSystemRollbackConfiguration,
				Update: expandApplicationSystemRollbackConfigurationUpdate(tc.args.block),
			}
			ignoreUnexported := cmpopts.IgnoreUnexported(
				awstypes.ApplicationSystemRollbackConfiguration{},
				awstypes.ApplicationSystemRollbackConfigurationUpdate{},
			)
			if diff := cmp.Diff(tc.want, got, ignoreUnexported); diff != "" {
				t.Errorf("-want +got:\n%s", diff)
			}
		})
	}
}

func TestFlattenApplicationSystemRollbackConfigurationIntoState(t *testing.T) {
	t.Parallel()

	type args struct {
		description *awstypes.ApplicationSystemRollbackConfigurationDescription
	}
	type want struct {
		Block []any
	}
	cases := map[string]struct {
		args args
		want want
	}{
		"NotReturned": {
			args: args{},
			want: want{},
		},
		"Enabled": {
			args: args{description: &awstypes.ApplicationSystemRollbackConfigurationDescription{RollbackEnabled: new(true)}},
			want: want{Block: []any{map[string]any{"rollback_enabled": true}}},
		},
		"Disabled": {
			args: args{description: &awstypes.ApplicationSystemRollbackConfigurationDescription{RollbackEnabled: new(false)}},
			want: want{Block: []any{map[string]any{"rollback_enabled": false}}},
		},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			d := schema.TestResourceDataRaw(t, resourceApplication().SchemaMap(), map[string]any{})
			flattened := flattenApplicationConfigurationDescription(&awstypes.ApplicationConfigurationDescription{
				ApplicationSystemRollbackConfigurationDescription: tc.args.description,
			})
			if err := d.Set("application_configuration", flattened); err != nil {
				t.Fatalf("setting application_configuration: %s", err)
			}

			got := want{Block: d.Get("application_configuration.0." + systemRollbackConfigurationAttribute).([]any)}
			if diff := cmp.Diff(tc.want, got, cmpopts.EquateEmpty()); diff != "" {
				t.Errorf("-want +got:\n%s", diff)
			}
		})
	}
}

const maintenanceConfigurationAttribute = "application_maintenance_configuration"

func TestApplicationMaintenanceConfigurationSchemaLeavesUnconfiguredApplicationsWithoutDiff(t *testing.T) {
	t.Parallel()

	block, ok := resourceApplication().SchemaMap()[maintenanceConfigurationAttribute]
	if !ok {
		t.Fatalf("attribute %q missing", maintenanceConfigurationAttribute)
	}

	type want struct {
		Type               schema.ValueType
		Optional, Computed bool
		MaxItems           int
	}
	got := want{Type: block.Type, Optional: block.Optional, Computed: block.Computed, MaxItems: block.MaxItems}
	if diff := cmp.Diff(want{Type: schema.TypeList, Optional: true, Computed: true, MaxItems: 1}, got); diff != "" {
		t.Errorf("-want +got:\n%s", diff)
	}
}

func TestExpandApplicationMaintenanceConfigurationUpdate(t *testing.T) {
	t.Parallel()

	type args struct {
		block []any
	}
	type want struct {
		Update *awstypes.ApplicationMaintenanceConfigurationUpdate
	}
	cases := map[string]struct {
		args args
		want want
	}{
		"Unset": {
			args: args{block: []any{}},
			want: want{},
		},
		"StartTimeOnly": {
			args: args{block: []any{map[string]any{
				"application_maintenance_window_start_time": "22:30",
				"application_maintenance_window_end_time":   "06:30",
			}}},
			want: want{Update: &awstypes.ApplicationMaintenanceConfigurationUpdate{ApplicationMaintenanceWindowStartTimeUpdate: new("22:30")}},
		},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			got := want{Update: expandApplicationMaintenanceConfigurationUpdate(tc.args.block)}
			if diff := cmp.Diff(tc.want, got, cmpopts.IgnoreUnexported(awstypes.ApplicationMaintenanceConfigurationUpdate{})); diff != "" {
				t.Errorf("-want +got:\n%s", diff)
			}
		})
	}
}

func TestFlattenApplicationMaintenanceConfigurationDescriptionIntoState(t *testing.T) {
	t.Parallel()

	type args struct {
		description *awstypes.ApplicationMaintenanceConfigurationDescription
	}
	type want struct {
		Block []any
	}
	cases := map[string]struct {
		args args
		want want
	}{
		"NotReturned": {
			args: args{},
			want: want{},
		},
		"Returned": {
			args: args{description: &awstypes.ApplicationMaintenanceConfigurationDescription{
				ApplicationMaintenanceWindowStartTime: new("22:30"),
				ApplicationMaintenanceWindowEndTime:   new("06:30"),
			}},
			want: want{Block: []any{map[string]any{
				"application_maintenance_window_start_time": "22:30",
				"application_maintenance_window_end_time":   "06:30",
			}}},
		},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			d := schema.TestResourceDataRaw(t, resourceApplication().SchemaMap(), map[string]any{})
			if err := d.Set(maintenanceConfigurationAttribute, flattenApplicationMaintenanceConfigurationDescription(tc.args.description)); err != nil {
				t.Fatalf("setting %s: %s", maintenanceConfigurationAttribute, err)
			}

			got := want{Block: d.Get(maintenanceConfigurationAttribute).([]any)}
			if diff := cmp.Diff(tc.want, got, cmpopts.EquateEmpty()); diff != "" {
				t.Errorf("-want +got:\n%s", diff)
			}
		})
	}
}
