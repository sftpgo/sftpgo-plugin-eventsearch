// Copyright (C) 2021-2026 Nicola Murino
//
// This program is free software: you can redistribute it and/or modify
// it under the terms of the GNU Affero General Public License as published
// by the Free Software Foundation, version 3.
//
// This program is distributed in the hope that it will be useful,
// but WITHOUT ANY WARRANTY; without even the implied warranty of
// MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE. See the
// GNU Affero General Public License for more details.
//
// You should have received a copy of the GNU Affero General Public License
// along with this program. If not, see <https://www.gnu.org/licenses/>.

package db

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/rs/xid"
	"github.com/sftpgo/sdk/plugin/eventsearcher"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSearchFsEvents(t *testing.T) {
	fsEvents := []FsEvent{
		{
			ID:                xid.New().String(),
			Timestamp:         100,
			Action:            "upload",
			Username:          "username1",
			FsPath:            "/tmp/file.txt",
			FsTargetPath:      "/tmp/target.txt",
			VirtualPath:       "file.txt",
			VirtualTargetPath: "target.txt",
			SSHCmd:            "scp",
			FileSize:          123,
			Status:            1,
			Protocol:          "SFTP",
			IP:                "::1",
			SessionID:         "1",
			InstanceID:        "instance1",
			FsProvider:        0,
			Bucket:            "",
			Endpoint:          "endpoint1",
			OpenFlags:         512,
			Role:              "role1",
		},
		{
			ID:                xid.New().String(),
			Timestamp:         101,
			Action:            "download",
			Username:          "username2",
			FsPath:            "/tmp/file.txt",
			FsTargetPath:      "/tmp/target.txt",
			VirtualPath:       "file.txt",
			VirtualTargetPath: "target.txt",
			SSHCmd:            "",
			FileSize:          123,
			Status:            2,
			Protocol:          "SFTP",
			IP:                "::1",
			SessionID:         "2",
			InstanceID:        "instance2",
			FsProvider:        0,
			Bucket:            "",
			Endpoint:          "",
			OpenFlags:         0,
			Role:              "role1",
		},
		{
			ID:                xid.New().String(),
			Timestamp:         101,
			Action:            "upload",
			Username:          "username3",
			FsPath:            "/tmp/file.txt",
			FsTargetPath:      "/tmp/target.txt",
			VirtualPath:       "file.txt",
			VirtualTargetPath: "target.txt",
			SSHCmd:            "",
			FileSize:          123,
			Status:            2,
			Protocol:          "SFTP",
			IP:                "::1",
			SessionID:         "3",
			InstanceID:        "instance1",
			FsProvider:        0,
			Bucket:            "",
			Endpoint:          "",
			OpenFlags:         0,
			Role:              "role2",
		},
		{
			ID:                xid.New().String(),
			Timestamp:         101,
			Action:            "download",
			Username:          "username4",
			FsPath:            "/tmp/file.txt",
			FsTargetPath:      "/tmp/target.txt",
			VirtualPath:       "file.txt",
			VirtualTargetPath: "target.txt",
			SSHCmd:            "scp",
			FileSize:          123,
			Status:            2,
			Protocol:          "SFTP",
			IP:                "::1",
			SessionID:         "4",
			InstanceID:        "instance2",
			FsProvider:        2,
			Bucket:            "bucket4",
			Endpoint:          "",
			OpenFlags:         0,
		},
		{
			ID:                xid.New().String(),
			Timestamp:         102,
			Action:            "download",
			Username:          "username5",
			FsPath:            "/tmp/file.txt",
			FsTargetPath:      "/tmp/target.txt",
			VirtualPath:       "file.txt",
			VirtualTargetPath: "target.txt",
			SSHCmd:            "scp",
			FileSize:          123,
			Status:            3,
			Protocol:          "SCP",
			IP:                "127.0.0.1",
			SessionID:         "5",
			InstanceID:        "instance3",
			FsProvider:        1,
			Bucket:            "bucket5",
			Endpoint:          "",
			OpenFlags:         0,
		},
	}

	for _, ev := range fsEvents {
		err := insertTestFsEvent(ev)
		assert.NoError(t, err)
	}
	defer func() {
		err := deleteAllFsEvents()
		assert.NoError(t, err)
	}()

	s := Searcher{}
	_, err := s.SearchFsEvents(&eventsearcher.FsEventSearch{
		CommonSearchParams: eventsearcher.CommonSearchParams{
			Limit: 0,
		},
	})
	assert.ErrorIs(t, err, errNoLimit)

	// test order ASC
	data, err := s.SearchFsEvents(&eventsearcher.FsEventSearch{
		CommonSearchParams: eventsearcher.CommonSearchParams{
			Limit: 100,
			Order: 1,
		},
		FsProvider: -1,
	})
	assert.NoError(t, err)

	var events []FsEvent
	err = json.Unmarshal(data, &events)
	assert.NoError(t, err)
	assert.Len(t, events, 5)
	assert.Equal(t, fsEvents[0].ID, events[0].ID)
	assert.Equal(t, fsEvents[4].ID, events[4].ID)
	// test order DESC
	data, err = s.SearchFsEvents(&eventsearcher.FsEventSearch{
		CommonSearchParams: eventsearcher.CommonSearchParams{
			Limit: 100,
			Order: 0,
		},
		FsProvider: -1,
	})
	assert.NoError(t, err)

	events = nil
	err = json.Unmarshal(data, &events)
	assert.NoError(t, err)
	assert.Len(t, events, 5)
	assert.Equal(t, fsEvents[4].ID, events[0].ID)
	assert.Equal(t, fsEvents[0].ID, events[4].ID)
	// test limit and pagination
	data, err = s.SearchFsEvents(&eventsearcher.FsEventSearch{
		CommonSearchParams: eventsearcher.CommonSearchParams{
			Limit: 2,
			Order: 1,
		},
		FsProvider: -1,
	})
	assert.NoError(t, err)

	events = nil
	err = json.Unmarshal(data, &events)
	assert.NoError(t, err)
	assert.Len(t, events, 2)
	assert.Equal(t, fsEvents[0].ID, events[0].ID)
	assert.Equal(t, fsEvents[1].ID, events[1].ID)
	// get next page
	data, err = s.SearchFsEvents(&eventsearcher.FsEventSearch{
		CommonSearchParams: eventsearcher.CommonSearchParams{
			StartTimestamp: events[1].Timestamp,
			Limit:          2,
			Order:          1,
			FromID:         events[1].ID,
		},
		FsProvider: -1,
	})
	assert.NoError(t, err)

	events = nil
	err = json.Unmarshal(data, &events)
	assert.NoError(t, err)
	assert.Len(t, events, 2)
	assert.Equal(t, fsEvents[2].ID, events[0].ID)
	assert.Equal(t, fsEvents[3].ID, events[1].ID)
	// get last page
	data, err = s.SearchFsEvents(&eventsearcher.FsEventSearch{
		CommonSearchParams: eventsearcher.CommonSearchParams{
			StartTimestamp: events[1].Timestamp,
			Limit:          2,
			Order:          1,
			FromID:         events[1].ID,
		},
		FsProvider: -1,
	})
	assert.NoError(t, err)
	events = nil
	err = json.Unmarshal(data, &events)
	assert.NoError(t, err)
	assert.Len(t, events, 1)
	assert.Equal(t, fsEvents[4].ID, events[0].ID)
	// get previous page
	data, err = s.SearchFsEvents(&eventsearcher.FsEventSearch{
		CommonSearchParams: eventsearcher.CommonSearchParams{
			EndTimestamp: events[0].Timestamp,
			Limit:        2,
			Order:        0,
			FromID:       events[0].ID,
		},
		FsProvider: -1,
	})
	assert.NoError(t, err)

	events = nil
	err = json.Unmarshal(data, &events)
	assert.NoError(t, err)
	assert.Len(t, events, 2)
	assert.Equal(t, fsEvents[3].ID, events[0].ID)
	assert.Equal(t, fsEvents[2].ID, events[1].ID)
	// get first page
	data, err = s.SearchFsEvents(&eventsearcher.FsEventSearch{
		CommonSearchParams: eventsearcher.CommonSearchParams{
			EndTimestamp: events[1].Timestamp,
			Limit:        2,
			Order:        0,
			FromID:       events[1].ID,
		},
		FsProvider: -1,
	})
	assert.NoError(t, err)

	events = nil
	err = json.Unmarshal(data, &events)
	assert.NoError(t, err)
	assert.Len(t, events, 2)
	assert.Equal(t, fsEvents[1].ID, events[0].ID)
	assert.Equal(t, fsEvents[0].ID, events[1].ID)
	// paginate starting from DESC
	data, err = s.SearchFsEvents(&eventsearcher.FsEventSearch{
		CommonSearchParams: eventsearcher.CommonSearchParams{
			Limit: 2,
			Order: 0,
		},
		FsProvider: -1,
	})
	assert.NoError(t, err)

	events = nil
	err = json.Unmarshal(data, &events)
	assert.NoError(t, err)
	assert.Len(t, events, 2)
	assert.Equal(t, fsEvents[4].ID, events[0].ID)
	assert.Equal(t, fsEvents[3].ID, events[1].ID)
	// get next page
	data, err = s.SearchFsEvents(&eventsearcher.FsEventSearch{
		CommonSearchParams: eventsearcher.CommonSearchParams{
			EndTimestamp: events[1].Timestamp,
			Limit:        2,
			Order:        0,
			FromID:       events[1].ID,
		},
		FsProvider: -1,
	})
	assert.NoError(t, err)

	events = nil
	err = json.Unmarshal(data, &events)
	assert.NoError(t, err)
	assert.Len(t, events, 2)
	assert.Equal(t, fsEvents[2].ID, events[0].ID)
	assert.Equal(t, fsEvents[1].ID, events[1].ID)
	// get last page
	data, err = s.SearchFsEvents(&eventsearcher.FsEventSearch{
		CommonSearchParams: eventsearcher.CommonSearchParams{
			EndTimestamp: events[1].Timestamp,
			Limit:        2,
			Order:        0,
			FromID:       events[1].ID,
		},
		FsProvider: -1,
	})
	assert.NoError(t, err)
	events = nil
	err = json.Unmarshal(data, &events)
	assert.NoError(t, err)
	assert.Len(t, events, 1)
	assert.Equal(t, fsEvents[0].ID, events[0].ID)
	// get previous page
	data, err = s.SearchFsEvents(&eventsearcher.FsEventSearch{
		CommonSearchParams: eventsearcher.CommonSearchParams{
			StartTimestamp: events[0].Timestamp,
			Limit:          2,
			Order:          1,
			FromID:         events[0].ID,
		},
		FsProvider: -1,
	})
	assert.NoError(t, err)

	events = nil
	err = json.Unmarshal(data, &events)
	assert.NoError(t, err)
	assert.Len(t, events, 2)
	assert.Equal(t, fsEvents[1].ID, events[0].ID)
	assert.Equal(t, fsEvents[2].ID, events[1].ID)
	// get first page
	data, err = s.SearchFsEvents(&eventsearcher.FsEventSearch{
		CommonSearchParams: eventsearcher.CommonSearchParams{
			StartTimestamp: events[1].Timestamp,
			Limit:          2,
			Order:          1,
			FromID:         events[1].ID,
		},
		FsProvider: -1,
	})
	assert.NoError(t, err)

	events = nil
	err = json.Unmarshal(data, &events)
	assert.NoError(t, err)
	assert.Len(t, events, 2)
	assert.Equal(t, fsEvents[3].ID, events[0].ID)
	assert.Equal(t, fsEvents[4].ID, events[1].ID)

	// test other search conditions
	data, err = s.SearchFsEvents(&eventsearcher.FsEventSearch{
		CommonSearchParams: eventsearcher.CommonSearchParams{
			Username: "username1",
			Limit:    100,
		},
		FsProvider: -1,
	})
	assert.NoError(t, err)
	events = nil
	err = json.Unmarshal(data, &events)
	assert.NoError(t, err)
	assert.Len(t, events, 1)
	assert.Equal(t, fsEvents[0], events[0])

	data, err = s.SearchFsEvents(&eventsearcher.FsEventSearch{
		CommonSearchParams: eventsearcher.CommonSearchParams{
			Limit: 100,
			Order: 1,
			IP:    "::1",
		},
		FsProvider: -1,
	})
	assert.NoError(t, err)
	events = nil
	err = json.Unmarshal(data, &events)
	assert.NoError(t, err)
	assert.Len(t, events, 4)
	assert.Equal(t, fsEvents[:4], events)

	data, err = s.SearchFsEvents(&eventsearcher.FsEventSearch{
		CommonSearchParams: eventsearcher.CommonSearchParams{
			Limit: 100,
		},
		SSHCmd:     "scp",
		FsProvider: -1,
	})
	assert.NoError(t, err)
	events = nil
	err = json.Unmarshal(data, &events)
	assert.NoError(t, err)
	assert.Len(t, events, 3)

	data, err = s.SearchFsEvents(&eventsearcher.FsEventSearch{
		CommonSearchParams: eventsearcher.CommonSearchParams{
			Limit: 100,
		},
		SSHCmd:     "sha256sum",
		FsProvider: -1,
	})
	assert.NoError(t, err)
	events = nil
	err = json.Unmarshal(data, &events)
	assert.NoError(t, err)
	assert.Len(t, events, 0)

	data, err = s.SearchFsEvents(&eventsearcher.FsEventSearch{
		CommonSearchParams: eventsearcher.CommonSearchParams{
			Limit: 100,
		},
		Actions:    []string{"upload", "download", "rename"},
		FsProvider: -1,
	})
	assert.NoError(t, err)
	events = nil
	err = json.Unmarshal(data, &events)
	assert.NoError(t, err)
	assert.Len(t, events, 5)

	data, err = s.SearchFsEvents(&eventsearcher.FsEventSearch{
		CommonSearchParams: eventsearcher.CommonSearchParams{
			Limit: 100,
		},
		Actions:    []string{"rename"},
		FsProvider: -1,
	})
	assert.NoError(t, err)
	events = nil
	err = json.Unmarshal(data, &events)
	assert.NoError(t, err)
	assert.Len(t, events, 0)

	data, err = s.SearchFsEvents(&eventsearcher.FsEventSearch{
		CommonSearchParams: eventsearcher.CommonSearchParams{
			Limit: 100,
		},
		Protocols:  []string{"SFTP", "HTTP"},
		FsProvider: -1,
	})
	assert.NoError(t, err)
	events = nil
	err = json.Unmarshal(data, &events)
	assert.NoError(t, err)
	assert.Len(t, events, 4)

	data, err = s.SearchFsEvents(&eventsearcher.FsEventSearch{
		CommonSearchParams: eventsearcher.CommonSearchParams{
			Limit: 100,
		},
		Protocols:  []string{"SCP"},
		FsProvider: -1,
	})
	assert.NoError(t, err)
	events = nil
	err = json.Unmarshal(data, &events)
	assert.NoError(t, err)
	assert.Len(t, events, 1)

	data, err = s.SearchFsEvents(&eventsearcher.FsEventSearch{
		CommonSearchParams: eventsearcher.CommonSearchParams{
			InstanceIDs: []string{"instance1"},
			Limit:       100,
		},
		FsProvider: -1,
	})
	assert.NoError(t, err)
	events = nil
	err = json.Unmarshal(data, &events)
	assert.NoError(t, err)
	assert.Len(t, events, 2)

	data, err = s.SearchFsEvents(&eventsearcher.FsEventSearch{
		CommonSearchParams: eventsearcher.CommonSearchParams{
			InstanceIDs: []string{"instance1", "instance3"},
			Limit:       100,
		},
		FsProvider: -1,
	})
	assert.NoError(t, err)
	events = nil
	err = json.Unmarshal(data, &events)
	assert.NoError(t, err)
	assert.Len(t, events, 3)

	data, err = s.SearchFsEvents(&eventsearcher.FsEventSearch{
		CommonSearchParams: eventsearcher.CommonSearchParams{
			InstanceIDs: []string{"instance1", "instance2", "instance3"},
			Limit:       100,
		},
		Statuses:   []int32{1},
		FsProvider: -1,
	})
	assert.NoError(t, err)
	events = nil
	err = json.Unmarshal(data, &events)
	assert.NoError(t, err)
	assert.Len(t, events, 1)

	data, err = s.SearchFsEvents(&eventsearcher.FsEventSearch{
		CommonSearchParams: eventsearcher.CommonSearchParams{
			InstanceIDs: []string{"instance1", "instance2", "instance3"},
			Limit:       100,
		},
		Statuses:   []int32{1, 2, 3},
		FsProvider: -1,
	})
	assert.NoError(t, err)
	events = nil
	err = json.Unmarshal(data, &events)
	assert.NoError(t, err)
	assert.Len(t, events, 5)

	data, err = s.SearchFsEvents(&eventsearcher.FsEventSearch{
		CommonSearchParams: eventsearcher.CommonSearchParams{
			Limit: 100,
		},
		FsProvider: 0,
	})
	assert.NoError(t, err)
	events = nil
	err = json.Unmarshal(data, &events)
	assert.NoError(t, err)
	assert.Len(t, events, 3)

	data, err = s.SearchFsEvents(&eventsearcher.FsEventSearch{
		CommonSearchParams: eventsearcher.CommonSearchParams{
			Limit: 100,
		},
		FsProvider: 1,
	})
	assert.NoError(t, err)
	events = nil
	err = json.Unmarshal(data, &events)
	assert.NoError(t, err)
	assert.Len(t, events, 1)

	data, err = s.SearchFsEvents(&eventsearcher.FsEventSearch{
		CommonSearchParams: eventsearcher.CommonSearchParams{
			Limit: 100,
		},
		FsProvider: 100,
	})
	assert.NoError(t, err)
	events = nil
	err = json.Unmarshal(data, &events)
	assert.NoError(t, err)
	assert.Len(t, events, 0)

	data, err = s.SearchFsEvents(&eventsearcher.FsEventSearch{
		CommonSearchParams: eventsearcher.CommonSearchParams{
			Limit: 100,
		},
		FsProvider: -1,
		Bucket:     "bucket5",
	})
	assert.NoError(t, err)
	events = nil
	err = json.Unmarshal(data, &events)
	assert.NoError(t, err)
	assert.Len(t, events, 1)

	data, err = s.SearchFsEvents(&eventsearcher.FsEventSearch{
		CommonSearchParams: eventsearcher.CommonSearchParams{
			Limit: 100,
		},
		FsProvider: -1,
		Bucket:     "bucke",
	})
	assert.NoError(t, err)
	events = nil
	err = json.Unmarshal(data, &events)
	assert.NoError(t, err)
	assert.Len(t, events, 0)

	data, err = s.SearchFsEvents(&eventsearcher.FsEventSearch{
		CommonSearchParams: eventsearcher.CommonSearchParams{
			Limit: 100,
		},
		FsProvider: -1,
		Endpoint:   "endpoint1",
	})
	assert.NoError(t, err)
	events = nil
	err = json.Unmarshal(data, &events)
	assert.NoError(t, err)
	assert.Len(t, events, 1)

	data, err = s.SearchFsEvents(&eventsearcher.FsEventSearch{
		CommonSearchParams: eventsearcher.CommonSearchParams{
			Limit: 100,
		},
		FsProvider: -1,
		Endpoint:   "endpo",
	})
	assert.NoError(t, err)
	events = nil
	err = json.Unmarshal(data, &events)
	assert.NoError(t, err)
	assert.Len(t, events, 0)

	data, err = s.SearchFsEvents(&eventsearcher.FsEventSearch{
		CommonSearchParams: eventsearcher.CommonSearchParams{
			Limit: 100,
			Role:  "role1",
		},
	})
	assert.NoError(t, err)
	events = nil
	err = json.Unmarshal(data, &events)
	assert.NoError(t, err)
	assert.Len(t, events, 2)

	data, err = s.SearchFsEvents(&eventsearcher.FsEventSearch{
		CommonSearchParams: eventsearcher.CommonSearchParams{
			Limit: 100,
			Role:  "role2",
		},
	})
	assert.NoError(t, err)
	events = nil
	err = json.Unmarshal(data, &events)
	assert.NoError(t, err)
	assert.Len(t, events, 1)

	data, err = s.SearchFsEvents(&eventsearcher.FsEventSearch{
		CommonSearchParams: eventsearcher.CommonSearchParams{
			Limit: 100,
			Role:  "role3",
		},
	})
	assert.NoError(t, err)
	events = nil
	err = json.Unmarshal(data, &events)
	assert.NoError(t, err)
	assert.Len(t, events, 0)
}

func TestSearchProviderEvents(t *testing.T) {
	providerEvents := []ProviderEvent{
		{ID: xid.New().String(), Timestamp: 100, Action: "add", Username: "username1", IP: "127.1.1.1", ObjectType: "api_key", ObjectName: "123", ObjectData: []byte("data"), Role: "role1", InstanceID: "instance1"},
		{ID: xid.New().String(), Timestamp: 101, Action: "delete", Username: "username2", IP: "127.1.0.1", ObjectType: "admin", ObjectName: "456", ObjectData: []byte("data"), InstanceID: "instance2"},
		{ID: xid.New().String(), Timestamp: 101, Action: "update", Username: "username3", IP: "127.1.0.1", ObjectType: "user", ObjectName: "678", ObjectData: []byte("data"), InstanceID: "instance1"},
		{ID: xid.New().String(), Timestamp: 101, Action: "update", Username: "username4", IP: "127.1.0.1", ObjectType: "user", ObjectName: "678", ObjectData: []byte("data"), InstanceID: "instance1"},
		{ID: xid.New().String(), Timestamp: 102, Action: "update", Username: "username5", IP: "127.1.0.1", ObjectType: "admin", ObjectName: "0123", ObjectData: []byte("data"), InstanceID: "instance3"},
	}

	for _, ev := range providerEvents {
		err := insertTestProviderEvent(ev)
		assert.NoError(t, err)
	}
	defer func() {
		err := deleteAllProviderEvents()
		assert.NoError(t, err)
	}()

	s := Searcher{}
	_, err := s.SearchProviderEvents(&eventsearcher.ProviderEventSearch{})
	assert.ErrorIs(t, err, errNoLimit)
	// test order ASC
	data, err := s.SearchProviderEvents(&eventsearcher.ProviderEventSearch{
		CommonSearchParams: eventsearcher.CommonSearchParams{
			Limit: 100,
			Order: 1,
		},
	})
	assert.NoError(t, err)
	var events []ProviderEvent
	err = json.Unmarshal(data, &events)
	assert.NoError(t, err)
	assert.Len(t, events, 5)
	assert.Equal(t, providerEvents[0].ID, events[0].ID)
	assert.Equal(t, providerEvents[4].ID, events[4].ID)
	for _, ev := range events {
		assert.Equal(t, []byte("data"), ev.ObjectData)
	}
	// test omit object data
	data, err = s.SearchProviderEvents(&eventsearcher.ProviderEventSearch{
		CommonSearchParams: eventsearcher.CommonSearchParams{
			Limit: 1,
			Order: 1,
		},
		OmitObjectData: true,
	})
	assert.NoError(t, err)
	events = nil
	err = json.Unmarshal(data, &events)
	assert.NoError(t, err)
	if assert.Len(t, events, 1) {
		assert.Nil(t, events[0].ObjectData)
	}
	// test order DESC
	data, err = s.SearchProviderEvents(&eventsearcher.ProviderEventSearch{
		CommonSearchParams: eventsearcher.CommonSearchParams{
			Limit: 100,
			Order: 0,
		},
	})
	assert.NoError(t, err)

	events = nil
	err = json.Unmarshal(data, &events)
	assert.NoError(t, err)
	assert.Len(t, events, 5)
	assert.Equal(t, providerEvents[4].ID, events[0].ID)
	assert.Equal(t, providerEvents[0].ID, events[4].ID)
	// test limit and pagination
	data, err = s.SearchProviderEvents(&eventsearcher.ProviderEventSearch{
		CommonSearchParams: eventsearcher.CommonSearchParams{
			Limit: 3,
			Order: 1,
		},
	})
	assert.NoError(t, err)

	events = nil
	err = json.Unmarshal(data, &events)
	assert.NoError(t, err)
	assert.Len(t, events, 3)
	assert.Equal(t, providerEvents[0].ID, events[0].ID)
	assert.Equal(t, providerEvents[2].ID, events[2].ID)
	// get next page
	data, err = s.SearchProviderEvents(&eventsearcher.ProviderEventSearch{
		CommonSearchParams: eventsearcher.CommonSearchParams{
			Limit:          3,
			Order:          1,
			StartTimestamp: events[2].Timestamp,
			FromID:         events[2].ID,
		},
	})
	assert.NoError(t, err)

	events = nil
	err = json.Unmarshal(data, &events)
	assert.NoError(t, err)
	assert.Len(t, events, 2)
	assert.Equal(t, providerEvents[3].ID, events[0].ID)
	assert.Equal(t, providerEvents[4].ID, events[1].ID)
	// get previous page
	data, err = s.SearchProviderEvents(&eventsearcher.ProviderEventSearch{
		CommonSearchParams: eventsearcher.CommonSearchParams{
			Limit:        3,
			Order:        0,
			EndTimestamp: events[0].Timestamp,
			FromID:       events[0].ID,
		},
	})
	assert.NoError(t, err)

	events = nil
	err = json.Unmarshal(data, &events)
	assert.NoError(t, err)
	assert.Len(t, events, 3)
	assert.Equal(t, providerEvents[2].ID, events[0].ID)
	assert.Equal(t, providerEvents[0].ID, events[2].ID)
	// test other search conditions
	data, err = s.SearchProviderEvents(&eventsearcher.ProviderEventSearch{
		CommonSearchParams: eventsearcher.CommonSearchParams{
			Limit: 100,
			Order: 0,
		},
		Actions: []string{"add", "delete"},
	})
	assert.NoError(t, err)
	events = nil
	err = json.Unmarshal(data, &events)
	assert.NoError(t, err)
	assert.Len(t, events, 2)

	data, err = s.SearchProviderEvents(&eventsearcher.ProviderEventSearch{
		CommonSearchParams: eventsearcher.CommonSearchParams{
			Limit:    100,
			Order:    0,
			Username: "username1",
			IP:       "127.1.1.1",
		},
	})
	assert.NoError(t, err)
	events = nil
	err = json.Unmarshal(data, &events)
	assert.NoError(t, err)
	assert.Len(t, events, 1)
	assert.Equal(t, providerEvents[0].ID, events[0].ID)

	data, err = s.SearchProviderEvents(&eventsearcher.ProviderEventSearch{
		CommonSearchParams: eventsearcher.CommonSearchParams{
			Limit: 100,
			Order: 0,
		},
		ObjectTypes: []string{"api_key", "user"},
	})
	assert.NoError(t, err)
	events = nil
	err = json.Unmarshal(data, &events)
	assert.NoError(t, err)
	assert.Len(t, events, 3)

	data, err = s.SearchProviderEvents(&eventsearcher.ProviderEventSearch{
		CommonSearchParams: eventsearcher.CommonSearchParams{
			Limit: 100,
			Order: 0,
		},
		ObjectName:  "123",
		ObjectTypes: []string{"api_key", "user"},
	})
	assert.NoError(t, err)
	events = nil
	err = json.Unmarshal(data, &events)
	assert.NoError(t, err)
	assert.Len(t, events, 1)
	assert.Equal(t, providerEvents[0].ID, events[0].ID)

	data, err = s.SearchProviderEvents(&eventsearcher.ProviderEventSearch{
		CommonSearchParams: eventsearcher.CommonSearchParams{
			Limit:       100,
			Order:       0,
			InstanceIDs: []string{"instance2", "instance3"},
		},
		ObjectName:  "123",
		ObjectTypes: []string{"api_key", "user"},
	})
	assert.NoError(t, err)
	events = nil
	err = json.Unmarshal(data, &events)
	assert.NoError(t, err)
	assert.Len(t, events, 0)

	data, err = s.SearchProviderEvents(&eventsearcher.ProviderEventSearch{
		CommonSearchParams: eventsearcher.CommonSearchParams{
			Limit:       100,
			Order:       0,
			InstanceIDs: []string{"instance2", "instance3"},
		},
		ObjectTypes: []string{"api_key", "admin"},
	})
	assert.NoError(t, err)
	events = nil
	err = json.Unmarshal(data, &events)
	assert.NoError(t, err)
	assert.Len(t, events, 2)

	data, err = s.SearchProviderEvents(&eventsearcher.ProviderEventSearch{
		CommonSearchParams: eventsearcher.CommonSearchParams{
			Limit: 100,
			Role:  "role1",
		},
	})
	assert.NoError(t, err)
	events = nil
	err = json.Unmarshal(data, &events)
	assert.NoError(t, err)
	assert.Len(t, events, 1)

	data, err = s.SearchProviderEvents(&eventsearcher.ProviderEventSearch{
		CommonSearchParams: eventsearcher.CommonSearchParams{
			Limit: 100,
			Role:  "role3",
		},
	})
	assert.NoError(t, err)
	events = nil
	err = json.Unmarshal(data, &events)
	assert.NoError(t, err)
	assert.Len(t, events, 0)
}

func TestNullableColumns(t *testing.T) {
	ctx := context.Background()

	fsID := xid.New().String()
	var insertFsSQL string
	switch driverName {
	case driverNamePostgreSQL:
		insertFsSQL = `INSERT INTO eventstore_fs_events (id, "timestamp", action, username, protocol) VALUES ($1, $2, $3, $4, $5)`
	default:
		insertFsSQL = `INSERT INTO eventstore_fs_events (id, timestamp, action, username, protocol) VALUES (?, ?, ?, ?, ?)`
	}
	_, err := dbHandle.ExecContext(ctx, insertFsSQL, fsID, int64(999), "upload", "nulluser", "SFTP")
	require.NoError(t, err)
	defer func() {
		_, _ = dbHandle.ExecContext(ctx, "DELETE FROM eventstore_fs_events WHERE id = '"+fsID+"'")
	}()

	s := Searcher{}
	data, err := s.SearchFsEvents(&eventsearcher.FsEventSearch{
		CommonSearchParams: eventsearcher.CommonSearchParams{
			Limit:    1,
			Username: "nulluser",
		},
		FsProvider: -1,
	})
	require.NoError(t, err)
	var fsEvents []FsEvent
	err = json.Unmarshal(data, &fsEvents)
	require.NoError(t, err)
	require.Len(t, fsEvents, 1)
	assert.Equal(t, fsID, fsEvents[0].ID)
	assert.Equal(t, "", fsEvents[0].SSHCmd)
	assert.Equal(t, "", fsEvents[0].IP)
	assert.Equal(t, "", fsEvents[0].SessionID)
	assert.Equal(t, "", fsEvents[0].Bucket)
	assert.Equal(t, "", fsEvents[0].Endpoint)
	assert.Equal(t, "", fsEvents[0].Role)
	assert.Equal(t, "", fsEvents[0].InstanceID)
	assert.Equal(t, int64(0), fsEvents[0].FileSize)
	assert.Equal(t, int64(0), fsEvents[0].Elapsed)
	assert.Equal(t, 0, fsEvents[0].Status)
	assert.Equal(t, 0, fsEvents[0].FsProvider)
	assert.Equal(t, 0, fsEvents[0].OpenFlags)

	provID := xid.New().String()
	var insertProvSQL string
	switch driverName {
	case driverNamePostgreSQL:
		insertProvSQL = `INSERT INTO eventstore_provider_events (id, "timestamp", action, username) VALUES ($1, $2, $3, $4)`
	default:
		insertProvSQL = `INSERT INTO eventstore_provider_events (id, timestamp, action, username) VALUES (?, ?, ?, ?)`
	}
	_, err = dbHandle.ExecContext(ctx, insertProvSQL, provID, int64(999), "add", "nulluser")
	require.NoError(t, err)
	defer func() {
		_, _ = dbHandle.ExecContext(ctx, "DELETE FROM eventstore_provider_events WHERE id = '"+provID+"'")
	}()

	data, err = s.SearchProviderEvents(&eventsearcher.ProviderEventSearch{
		CommonSearchParams: eventsearcher.CommonSearchParams{
			Limit:    1,
			Username: "nulluser",
		},
	})
	require.NoError(t, err)
	var provEvents []ProviderEvent
	err = json.Unmarshal(data, &provEvents)
	require.NoError(t, err)
	require.Len(t, provEvents, 1)
	assert.Equal(t, provID, provEvents[0].ID)
	assert.Equal(t, "", provEvents[0].IP)
	assert.Equal(t, "", provEvents[0].ObjectType)
	assert.Equal(t, "", provEvents[0].ObjectName)
	assert.Nil(t, provEvents[0].ObjectData)
	assert.Equal(t, "", provEvents[0].Role)
	assert.Equal(t, "", provEvents[0].InstanceID)

	logID := xid.New().String()
	var insertLogSQL string
	switch driverName {
	case driverNamePostgreSQL:
		insertLogSQL = `INSERT INTO eventstore_log_events (id, "timestamp", event) VALUES ($1, $2, $3)`
	default:
		insertLogSQL = `INSERT INTO eventstore_log_events (id, timestamp, event) VALUES (?, ?, ?)`
	}
	_, err = dbHandle.ExecContext(ctx, insertLogSQL, logID, int64(999), 1)
	require.NoError(t, err)
	defer func() {
		_, _ = dbHandle.ExecContext(ctx, "DELETE FROM eventstore_log_events WHERE id = '"+logID+"'")
	}()

	data, err = s.SearchLogEvents(&eventsearcher.LogEventSearch{
		CommonSearchParams: eventsearcher.CommonSearchParams{
			Limit:          1,
			StartTimestamp: 999,
			EndTimestamp:   999,
		},
	})
	require.NoError(t, err)
	var logEvts []LogEvent
	err = json.Unmarshal(data, &logEvts)
	require.NoError(t, err)
	require.Len(t, logEvts, 1)
	assert.Equal(t, logID, logEvts[0].ID)
	assert.Equal(t, "", logEvts[0].Protocol)
	assert.Equal(t, "", logEvts[0].Username)
	assert.Equal(t, "", logEvts[0].IP)
	assert.Equal(t, "", logEvts[0].Message)
	assert.Equal(t, "", logEvts[0].Role)
	assert.Equal(t, "", logEvts[0].InstanceID)
}

func TestSearchLogEvents(t *testing.T) {
	logEvents := []LogEvent{
		{ID: xid.New().String(), Timestamp: 100, Event: 1, Protocol: "SSH", Username: "username1", IP: "127.1.1.1", Message: "error1", Role: "role1", InstanceID: "instance1"},
		{ID: xid.New().String(), Timestamp: 101, Event: 2, Protocol: "FTP", Username: "username2", IP: "127.1.0.1", Message: "error2", InstanceID: "instance2"},
		{ID: xid.New().String(), Timestamp: 101, Event: 3, Protocol: "FTP", Username: "username3", IP: "127.1.0.1", Message: "error3", InstanceID: "instance1"},
		{ID: xid.New().String(), Timestamp: 101, Event: 3, Protocol: "HTTP", Username: "username4", IP: "127.1.0.1", Message: "error4", InstanceID: "instance1"},
		{ID: xid.New().String(), Timestamp: 102, Event: 2, Protocol: "DAV", Username: "username5", IP: "127.1.0.1", Message: "error5", InstanceID: "instance3"},
	}

	for _, ev := range logEvents {
		err := insertTestLogEvent(ev)
		assert.NoError(t, err)
	}
	defer func() {
		err := deleteAllLogEvents()
		assert.NoError(t, err)
	}()

	s := Searcher{}
	_, err := s.SearchLogEvents(&eventsearcher.LogEventSearch{})
	assert.ErrorIs(t, err, errNoLimit)
	// test order ASC
	data, err := s.SearchLogEvents(&eventsearcher.LogEventSearch{
		CommonSearchParams: eventsearcher.CommonSearchParams{
			Limit: 100,
			Order: 1,
		},
	})
	assert.NoError(t, err)
	var events []LogEvent
	err = json.Unmarshal(data, &events)
	assert.NoError(t, err)
	assert.Len(t, events, 5)
	assert.Equal(t, logEvents[0].ID, events[0].ID)
	assert.Equal(t, logEvents[4].ID, events[4].ID)
	// test order DESC
	data, err = s.SearchLogEvents(&eventsearcher.LogEventSearch{
		CommonSearchParams: eventsearcher.CommonSearchParams{
			Limit: 100,
			Order: 0,
		},
	})
	assert.NoError(t, err)
	events = nil
	err = json.Unmarshal(data, &events)
	assert.NoError(t, err)
	assert.Len(t, events, 5)
	assert.Equal(t, logEvents[4].ID, events[0].ID)
	assert.Equal(t, logEvents[0].ID, events[4].ID)
	// test limit and pagination
	data, err = s.SearchLogEvents(&eventsearcher.LogEventSearch{
		CommonSearchParams: eventsearcher.CommonSearchParams{
			Limit: 3,
			Order: 1,
		},
	})
	assert.NoError(t, err)
	events = nil
	err = json.Unmarshal(data, &events)
	assert.NoError(t, err)
	assert.Len(t, events, 3)
	assert.Equal(t, logEvents[0].ID, events[0].ID)
	assert.Equal(t, logEvents[2].ID, events[2].ID)
	// get next page
	data, err = s.SearchLogEvents(&eventsearcher.LogEventSearch{
		CommonSearchParams: eventsearcher.CommonSearchParams{
			Limit:          3,
			Order:          1,
			StartTimestamp: events[2].Timestamp,
			FromID:         events[2].ID,
		},
	})
	assert.NoError(t, err)
	events = nil
	err = json.Unmarshal(data, &events)
	assert.NoError(t, err)
	assert.Len(t, events, 2)
	assert.Equal(t, logEvents[3].ID, events[0].ID)
	assert.Equal(t, logEvents[4].ID, events[1].ID)
	// get previous page
	data, err = s.SearchLogEvents(&eventsearcher.LogEventSearch{
		CommonSearchParams: eventsearcher.CommonSearchParams{
			Limit:        3,
			Order:        0,
			EndTimestamp: events[0].Timestamp,
			FromID:       events[0].ID,
		},
	})
	assert.NoError(t, err)
	events = nil
	err = json.Unmarshal(data, &events)
	assert.NoError(t, err)
	assert.Len(t, events, 3)
	assert.Equal(t, logEvents[2].ID, events[0].ID)
	assert.Equal(t, logEvents[0].ID, events[2].ID)
	// test other search conditions
	data, err = s.SearchLogEvents(&eventsearcher.LogEventSearch{
		CommonSearchParams: eventsearcher.CommonSearchParams{Limit: 100},
		Events:             []int32{100, 101},
	})
	assert.NoError(t, err)
	events = nil
	err = json.Unmarshal(data, &events)
	assert.NoError(t, err)
	assert.Len(t, events, 0)

	data, err = s.SearchLogEvents(&eventsearcher.LogEventSearch{
		CommonSearchParams: eventsearcher.CommonSearchParams{Limit: 100},
		Events:             []int32{1},
	})
	assert.NoError(t, err)
	events = nil
	err = json.Unmarshal(data, &events)
	assert.NoError(t, err)
	assert.Len(t, events, 1)

	data, err = s.SearchLogEvents(&eventsearcher.LogEventSearch{
		CommonSearchParams: eventsearcher.CommonSearchParams{Limit: 100},
		Protocols:          []string{"FTP", "DAV"},
	})
	assert.NoError(t, err)
	events = nil
	err = json.Unmarshal(data, &events)
	assert.NoError(t, err)
	assert.Len(t, events, 3)

	data, err = s.SearchLogEvents(&eventsearcher.LogEventSearch{
		CommonSearchParams: eventsearcher.CommonSearchParams{Limit: 100, Username: "u1"},
	})
	assert.NoError(t, err)
	events = nil
	err = json.Unmarshal(data, &events)
	assert.NoError(t, err)
	assert.Len(t, events, 0)

	data, err = s.SearchLogEvents(&eventsearcher.LogEventSearch{
		CommonSearchParams: eventsearcher.CommonSearchParams{Limit: 100, Username: "username1"},
	})
	assert.NoError(t, err)
	events = nil
	err = json.Unmarshal(data, &events)
	assert.NoError(t, err)
	assert.Len(t, events, 1)

	data, err = s.SearchLogEvents(&eventsearcher.LogEventSearch{
		CommonSearchParams: eventsearcher.CommonSearchParams{Limit: 100, Username: "username1", IP: "127.1.1.1"},
	})
	assert.NoError(t, err)
	events = nil
	err = json.Unmarshal(data, &events)
	assert.NoError(t, err)
	assert.Len(t, events, 1)

	data, err = s.SearchLogEvents(&eventsearcher.LogEventSearch{
		CommonSearchParams: eventsearcher.CommonSearchParams{Limit: 100, Username: "username1", IP: "127.1.0.1"},
	})
	assert.NoError(t, err)
	events = nil
	err = json.Unmarshal(data, &events)
	assert.NoError(t, err)
	assert.Len(t, events, 0)

	data, err = s.SearchLogEvents(&eventsearcher.LogEventSearch{
		CommonSearchParams: eventsearcher.CommonSearchParams{Limit: 100, InstanceIDs: []string{"instance2", "instance3"}},
	})
	assert.NoError(t, err)
	events = nil
	err = json.Unmarshal(data, &events)
	assert.NoError(t, err)
	assert.Len(t, events, 2)

	data, err = s.SearchLogEvents(&eventsearcher.LogEventSearch{
		CommonSearchParams: eventsearcher.CommonSearchParams{Limit: 100, Role: "role1"},
	})
	assert.NoError(t, err)
	events = nil
	err = json.Unmarshal(data, &events)
	assert.NoError(t, err)
	assert.Len(t, events, 1)

	data, err = s.SearchLogEvents(&eventsearcher.LogEventSearch{
		CommonSearchParams: eventsearcher.CommonSearchParams{Limit: 100, Role: "role123"},
	})
	assert.NoError(t, err)
	events = nil
	err = json.Unmarshal(data, &events)
	assert.NoError(t, err)
	assert.Len(t, events, 0)
}

const (
	idCursor = "zzz_cursor" // ts=1000
	idSameTs = "aaa_same"   // ts=1000, ID < idCursor
	idLater  = "aaa_later"  // ts=2000, ID < idCursor
	idLatest = "zzz_later"  // ts=3000
)

func TestCompositeCursorPagination(t *testing.T) {
	require.NoError(t, deleteAllFsEvents())
	require.NoError(t, deleteAllProviderEvents())
	require.NoError(t, deleteAllLogEvents())
	// the fixtures below must not leak into tests that assert on exact row counts
	t.Cleanup(func() {
		assert.NoError(t, deleteAllFsEvents())
		assert.NoError(t, deleteAllProviderEvents())
		assert.NoError(t, deleteAllLogEvents())
	})

	s := &Searcher{}

	// --- FS Events ---
	// Simulate multi-writer: later timestamps can have smaller IDs because
	// different machines/PIDs produce different xid prefixes.
	fsEvents := []FsEvent{
		{ID: idCursor, Timestamp: 1000, Action: "upload", Username: "u1", Protocol: "SFTP"},
		{ID: idLater, Timestamp: 2000, Action: "download", Username: "u2", Protocol: "SFTP"},
		{ID: idLatest, Timestamp: 3000, Action: "upload", Username: "u3", Protocol: "SFTP"},
		{ID: idSameTs, Timestamp: 1000, Action: "upload", Username: "u4", Protocol: "SFTP"},
	}
	for _, ev := range fsEvents {
		require.NoError(t, insertTestFsEvent(ev))
	}

	// DESC: cursor at zzz_later (ts=3000), should return aaa_later (ts=2000) and then
	// zzz_cursor (ts=1000) and aaa_same (ts=1000). aaa_later has smaller ID but earlier timestamp.
	data, err := s.SearchFsEvents(&eventsearcher.FsEventSearch{
		CommonSearchParams: eventsearcher.CommonSearchParams{
			Limit:  10,
			Order:  0, // DESC
			FromID: idLatest,
		},
		FsProvider: -1,
	})
	require.NoError(t, err)
	var events []FsEvent
	require.NoError(t, json.Unmarshal(data, &events))
	require.Len(t, events, 3, "DESC: must return all 3 events before cursor")
	assert.Equal(t, idLater, events[0].ID)  // ts=2000
	assert.Equal(t, idCursor, events[1].ID) // ts=1000, id > aaa_same
	assert.Equal(t, idSameTs, events[2].ID) // ts=1000, id < zzz_cursor

	// ASC: cursor at zzz_cursor (ts=1000), should return aaa_later (ts=2000) and zzz_later (ts=3000).
	// aaa_later has ID < zzz_cursor but timestamp > 1000 — old pagination would miss it.
	data, err = s.SearchFsEvents(&eventsearcher.FsEventSearch{
		CommonSearchParams: eventsearcher.CommonSearchParams{
			Limit:  10,
			Order:  1, // ASC
			FromID: idCursor,
		},
		FsProvider: -1,
	})
	require.NoError(t, err)
	events = nil
	require.NoError(t, json.Unmarshal(data, &events))
	require.Len(t, events, 2, "ASC: must return both events after cursor, including the one with smaller ID")
	assert.Equal(t, idLater, events[0].ID)
	assert.Equal(t, idLatest, events[1].ID)

	// ASC: cursor at aaa_same (ts=1000), should return zzz_cursor (same ts, larger id),
	// aaa_later (ts=2000), zzz_later (ts=3000)
	data, err = s.SearchFsEvents(&eventsearcher.FsEventSearch{
		CommonSearchParams: eventsearcher.CommonSearchParams{
			Limit:  10,
			Order:  1,
			FromID: idSameTs,
		},
		FsProvider: -1,
	})
	require.NoError(t, err)
	events = nil
	require.NoError(t, json.Unmarshal(data, &events))
	require.Len(t, events, 3)
	assert.Equal(t, idCursor, events[0].ID) // same ts, larger id
	assert.Equal(t, idLater, events[1].ID)
	assert.Equal(t, idLatest, events[2].ID)

	// --- Provider Events ---
	require.NoError(t, deleteAllProviderEvents())
	provEvents := []ProviderEvent{
		{ID: idCursor, Timestamp: 1000, Action: "add", Username: "admin1"},
		{ID: idLater, Timestamp: 2000, Action: "update", Username: "admin2"},
		{ID: idLatest, Timestamp: 3000, Action: "delete", Username: "admin3"},
	}
	for _, ev := range provEvents {
		require.NoError(t, insertTestProviderEvent(ev))
	}

	data, err = s.SearchProviderEvents(&eventsearcher.ProviderEventSearch{
		CommonSearchParams: eventsearcher.CommonSearchParams{
			Limit:  10,
			Order:  1,
			FromID: idCursor,
		},
	})
	require.NoError(t, err)
	var pEvents []ProviderEvent
	require.NoError(t, json.Unmarshal(data, &pEvents))
	require.Len(t, pEvents, 2, "provider ASC: must return both events after cursor")
	assert.Equal(t, idLater, pEvents[0].ID)
	assert.Equal(t, idLatest, pEvents[1].ID)

	// DESC from zzz_later
	data, err = s.SearchProviderEvents(&eventsearcher.ProviderEventSearch{
		CommonSearchParams: eventsearcher.CommonSearchParams{
			Limit:  10,
			Order:  0,
			FromID: idLatest,
		},
	})
	require.NoError(t, err)
	pEvents = nil
	require.NoError(t, json.Unmarshal(data, &pEvents))
	require.Len(t, pEvents, 2, "provider DESC: must return both events before cursor")
	assert.Equal(t, idLater, pEvents[0].ID)
	assert.Equal(t, idCursor, pEvents[1].ID)

	// --- Log Events ---
	require.NoError(t, deleteAllLogEvents())
	logEvents := []LogEvent{
		{ID: idCursor, Timestamp: 1000, Event: 1, Protocol: "SSH", Username: "u1", IP: "10.0.0.1"},
		{ID: idLater, Timestamp: 2000, Event: 5, Protocol: "SSH", Username: "u2", IP: "10.0.0.2"},
		{ID: idLatest, Timestamp: 3000, Event: 1, Protocol: "SFTP", Username: "u3", IP: "10.0.0.3"},
	}
	for _, ev := range logEvents {
		require.NoError(t, insertTestLogEvent(ev))
	}

	data, err = s.SearchLogEvents(&eventsearcher.LogEventSearch{
		CommonSearchParams: eventsearcher.CommonSearchParams{
			Limit:  10,
			Order:  1,
			FromID: idCursor,
		},
	})
	require.NoError(t, err)
	var lEvents []LogEvent
	require.NoError(t, json.Unmarshal(data, &lEvents))
	require.Len(t, lEvents, 2, "log ASC: must return both events after cursor")
	assert.Equal(t, idLater, lEvents[0].ID)
	assert.Equal(t, idLatest, lEvents[1].ID)

	// DESC from zzz_later
	data, err = s.SearchLogEvents(&eventsearcher.LogEventSearch{
		CommonSearchParams: eventsearcher.CommonSearchParams{
			Limit:  10,
			Order:  0,
			FromID: idLatest,
		},
	})
	require.NoError(t, err)
	lEvents = nil
	require.NoError(t, json.Unmarshal(data, &lEvents))
	require.Len(t, lEvents, 2, "log DESC: must return both events before cursor")
	assert.Equal(t, idLater, lEvents[0].ID)
	assert.Equal(t, idCursor, lEvents[1].ID)

	// cleanup
	require.NoError(t, deleteAllFsEvents())
	require.NoError(t, deleteAllProviderEvents())
	require.NoError(t, deleteAllLogEvents())
}

func TestCompositeCursorMissingRow(t *testing.T) {
	require.NoError(t, deleteAllFsEvents())
	t.Cleanup(func() { assert.NoError(t, deleteAllFsEvents()) })

	for _, ev := range []FsEvent{
		{ID: idCursor, Timestamp: 1000, Action: "upload", Username: "u1", Protocol: "SFTP"},
		{ID: idLater, Timestamp: 2000, Action: "upload", Username: "u2", Protocol: "SFTP"},
	} {
		require.NoError(t, insertTestFsEvent(ev))
	}

	s := &Searcher{}
	search := func(order int) []FsEvent {
		t.Helper()
		data, err := s.SearchFsEvents(&eventsearcher.FsEventSearch{
			CommonSearchParams: eventsearcher.CommonSearchParams{
				Limit:  10,
				Order:  order,
				FromID: "deleted_by_retention",
			},
			FsProvider: -1,
		})
		require.NoError(t, err)
		var events []FsEvent
		require.NoError(t, json.Unmarshal(data, &events))
		return events
	}

	events := search(1)
	require.Len(t, events, 2, "ASC: surviving events must still be returned")
	assert.Equal(t, idCursor, events[0].ID)
	assert.Equal(t, idLater, events[1].ID)

	assert.Empty(t, search(0), "DESC: everything past the cursor is already deleted")
}
