// SPDX-FileCopyrightText: (C) 2019 Grendel Authors
//
// SPDX-License-Identifier: GPL-3.0-or-later

package redfish

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/stmcginnis/gofish/schemas"
)

func (s *Service) jobsOne(ctx context.Context, t Target) (*JobList, error) {
	c, err := s.connect(ctx, t)
	if err != nil {
		return nil, err
	}
	defer c.Close()

	js, err := jobService(c)
	if err != nil {
		return nil, err
	}

	jobs, err := js.Jobs()
	if err != nil {
		return nil, err
	}

	sortJobsNewestFirst(jobs)

	return &JobList{Jobs: jobs}, nil
}

// sortJobsNewestFirst orders jobs by their latest timestamp, newest first. BMCs list the collection in whatever order they keep it, oldest first on an iDRAC, so the most recent job would otherwise sit at the bottom
func sortJobsNewestFirst(jobs []*schemas.Job) {
	slices.SortStableFunc(jobs, func(a, b *schemas.Job) int {
		if c := jobTime(b).Compare(jobTime(a)); c != 0 {
			return c
		}

		return compareJobIDs(b.ID, a.ID)
	})
}

// jobTime reads a job's timestamp. A job carrying none sorts as the oldest. iDRAC fills StartTime with placeholders like TIME_NOW, which fail to parse and fall through to the next field
func jobTime(j *schemas.Job) time.Time {
	for _, raw := range []string{j.CreationTime, j.StartTime, j.EndTime} {
		if ts, err := time.Parse(time.RFC3339, raw); err == nil {
			return ts
		}
	}

	return time.Time{}
}

// CompareJobIDs is compareJobIDs for other packages, which use it to tell the jobs queued after a known one
func CompareJobIDs(a, b string) int { return compareJobIDs(a, b) }

// compareJobIDs compares IDs by their trailing number when both have one, so JID_10 comes after JID_9. iDRAC job IDs encode when the job was created, which keeps the order right when the timestamps are missing
func compareJobIDs(a, b string) int {
	na, oka := trailingNumber(a)
	nb, okb := trailingNumber(b)
	if oka && okb && na != nb {
		if na < nb {
			return -1
		}
		return 1
	}

	return strings.Compare(a, b)
}

func trailingNumber(id string) (uint64, bool) {
	i := len(id)
	for i > 0 && id[i-1] >= '0' && id[i-1] <= '9' {
		i--
	}

	n, err := strconv.ParseUint(id[i:], 10, 64)
	return n, err == nil
}

func (s *Service) clearJobsOne(ctx context.Context, t Target, req ClearJobsRequest) (*Ack, error) {
	if !req.All && (len(req.IDs) == 0 || slices.Contains(req.IDs, "")) {
		return nil, errors.New("no job named and clear-all not requested")
	}

	c, err := s.connect(ctx, t)
	if err != nil {
		return nil, err
	}
	defer c.Close()

	js, err := jobService(c)
	if err != nil {
		return nil, err
	}

	if req.All && c.isDell() {
		target, err := dellDeleteJobQueueTarget(c)
		if err == nil {
			return clearDellJobQueue(c, js, target)
		}
		log.Debugf("%s: clearing jobs one at a time: %s", t.Name, err)
	}

	base := jobsCollection(js) + "/"

	var ids, uris []string
	if req.All {
		jobs, err := js.Jobs()
		if err != nil {
			return nil, err
		}

		if len(jobs) == 0 {
			return doneWith("no jobs to clear")
		}

		for _, job := range jobs {
			ids = append(ids, job.ID)
			uri := job.ODataID
			if uri == "" {
				uri = base + url.PathEscape(job.ID)
			}
			uris = append(uris, uri)
		}
	} else {
		ids = req.IDs
		for _, id := range ids {
			uris = append(uris, base+url.PathEscape(id))
		}
	}

	return clearEach(ctx, "job(s)", ids, func(i int) error {
		_, err := c.client.Delete(uris[i])
		return err
	})
}

// clearDellJobQueue empties the queue in one request. Deleting jobs one at a time takes an iDRAC a second or more each, so a long queue outlasts bmc.node_timeout
func clearDellJobQueue(c *conn, js *schemas.JobService, target string) (*Ack, error) {
	var coll struct {
		Count   *int              `json:"Members@odata.count"`
		Members []json.RawMessage `json:"Members"`
	}
	if err := c.getJSON(jobsCollection(js), &coll); err != nil {
		return nil, err
	}

	n := len(coll.Members)
	if coll.Count != nil {
		n = *coll.Count
	}
	if n == 0 {
		return doneWith("no jobs to clear")
	}

	// JID_CLEARALL_FORCE would also restart the Lifecycle Controller services, which is not what clearing the queue should do
	res, err := c.client.Post(target, map[string]string{"JobID": "JID_CLEARALL"})
	schemas.DeferredCleanupHTTPResponse(res)
	if err != nil {
		return nil, err
	}

	return doneWith("cleared %d job(s)", n)
}

// dellDeleteJobQueueTarget finds the DeleteJobQueue action through the manager's link to the DellJobService, which iDRAC firmware older than the service does not have
func dellDeleteJobQueueTarget(c *conn) (string, error) {
	m, err := dellManager(c)
	if err != nil {
		return "", err
	}

	var links struct {
		Links struct {
			Oem struct {
				Dell struct {
					DellJobService struct {
						ID string `json:"@odata.id"`
					}
				}
			}
		}
	}
	if err := json.Unmarshal(m.RawData, &links); err != nil {
		return "", fmt.Errorf("reading the manager's links: %w", err)
	}
	uri := links.Links.Oem.Dell.DellJobService.ID
	if uri == "" {
		return "", errors.New("idrac links no DellJobService")
	}

	var svc struct {
		Actions struct {
			DeleteJobQueue schemas.ActionTarget `json:"#DellJobService.DeleteJobQueue"`
		}
	}
	if err := c.getJSON(uri, &svc); err != nil {
		return "", err
	}
	if svc.Actions.DeleteJobQueue.Target == "" {
		return "", errors.New("DellJobService declares no DeleteJobQueue action")
	}

	return svc.Actions.DeleteJobQueue.Target, nil
}

// jobsCollection is the uri a job named by id is deleted under: the collection link the service advertises, which gofish keeps private, or the usual place when it advertises none
func jobsCollection(js *schemas.JobService) string {
	var doc struct {
		Jobs struct {
			ID string `json:"@odata.id"`
		}
	}
	if err := json.Unmarshal(js.RawData, &doc); err == nil && doc.Jobs.ID != "" {
		return strings.TrimRight(doc.Jobs.ID, "/")
	}
	return strings.TrimRight(js.ODataID, "/") + "/Jobs"
}

// jobService fails when the bmc has no job service, which gofish reports as a nil service and no error
func jobService(c *conn) (*schemas.JobService, error) {
	js, err := c.service.JobService()
	if err != nil {
		return nil, err
	}

	if js == nil {
		return nil, errors.New("bmc does not implement a redfish job service")
	}

	return js, nil
}
