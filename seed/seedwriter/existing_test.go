// -*- Mode: Go; indent-tabs-mode: t -*-

/*
 * Copyright (C) 2026 Canonical Ltd
 *
 * This program is free software: you can redistribute it and/or modify
 * it under the terms of the GNU General Public License version 3 as
 * published by the Free Software Foundation.
 *
 * This program is distributed in the hope that it will be useful,
 * but WITHOUT ANY WARRANTY; without even the implied warranty of
 * MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE.  See the
 * GNU General Public License for more details.
 *
 * You should have received a copy of the GNU General Public License
 * along with this program.  If not, see <http://www.gnu.org/licenses/>.
 *
 */

package seedwriter_test

import (
	"os"
	"path/filepath"

	. "gopkg.in/check.v1"

	"github.com/snapcore/snapd/seed/seedwriter"
	"github.com/snapcore/snapd/snap"
)

type existingSuite struct{}

var _ = Suite(&existingSuite{})

func (s *existingSuite) TestExistingSnaps(c *C) {
	seedDir := c.MkDir()
	err := os.WriteFile(filepath.Join(seedDir, "seed.yaml"), []byte(`snaps:
 - name: foo
   channel: latest/edge
   file: foo_12.snap
 - name: bar
   unasserted: true
   file: bar_1.0.snap
`), 0644)
	c.Assert(err, IsNil)

	// the snap files are not needed
	snaps, err := seedwriter.ExistingSnaps(seedDir)
	c.Assert(err, IsNil)
	c.Check(snaps, DeepEquals, []*seedwriter.ExistingSnap{
		{Name: "foo", Channel: "latest/edge", Revision: snap.R(12), Path: filepath.Join(seedDir, "snaps/foo_12.snap")},
		{Name: "bar", Path: filepath.Join(seedDir, "snaps/bar_1.0.snap")},
	})
}

func (s *existingSuite) TestExistingSnapsErrors(c *C) {
	seedDir := c.MkDir()
	_, err := seedwriter.ExistingSnaps(seedDir)
	c.Check(err, ErrorMatches, `cannot read seed yaml: .*no such file or directory`)

	err = os.WriteFile(filepath.Join(seedDir, "seed.yaml"), []byte("snaps:\n - name: foo\n   file: foo.snap\n"), 0644)
	c.Assert(err, IsNil)
	_, err = seedwriter.ExistingSnaps(seedDir)
	c.Check(err, ErrorMatches, `cannot find revision of seed snap "foo": .*`)
}
