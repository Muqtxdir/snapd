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

package seedwriter

import (
	"fmt"
	"path/filepath"

	"github.com/snapcore/snapd/seed/internal"
	"github.com/snapcore/snapd/snap"
)

// ExistingSnap is a snap listed in an already written seed.
type ExistingSnap struct {
	Name     string
	Channel  string
	Revision snap.Revision
	// Path is where the seed expects the snap file, which can be missing.
	Path string
}

// ExistingSnaps returns the snaps listed in the seed.yaml of the
// Core 16/18-style seed in seedDir. It does not check the snap files.
func ExistingSnaps(seedDir string) ([]*ExistingSnap, error) {
	seedYaml, err := internal.ReadSeedYaml(filepath.Join(seedDir, "seed.yaml"))
	if err != nil {
		return nil, err
	}
	snaps := make([]*ExistingSnap, 0, len(seedYaml.Snaps))
	for _, sn := range seedYaml.Snaps {
		existing := &ExistingSnap{
			Name:    sn.Name.String(),
			Channel: sn.Channel,
			Path:    filepath.Join(seedDir, "snaps", sn.File),
		}
		// unasserted snaps have no store revision
		if !sn.Unasserted {
			pi, err := snap.ParsePlaceInfoFromSnapFileName(sn.File)
			if err != nil {
				return nil, fmt.Errorf("cannot find revision of seed snap %q: %v", sn.Name, err)
			}
			existing.Revision = pi.SnapRevision()
		}
		snaps = append(snaps, existing)
	}
	return snaps, nil
}
