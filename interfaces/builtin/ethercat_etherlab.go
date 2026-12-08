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

package builtin

import (
	"fmt"
	"path/filepath"
	"regexp"

	"github.com/snapcore/snapd/interfaces"
	"github.com/snapcore/snapd/interfaces/apparmor"
	"github.com/snapcore/snapd/interfaces/udev"
	"github.com/snapcore/snapd/snap"
)

const ethercatEtherlabBaseDeclarationSlots = `
  ethercat-etherlab:
    allow-installation:
      slot-snap-type:
        - gadget
    deny-auto-connection: true
`

var ethercatEtherlabDevicePattern = regexp.MustCompile(`^/dev/EtherCAT[0-9]+$`)

type ethercatEtherlabInterface struct{}

func (iface *ethercatEtherlabInterface) Name() string {
	return "ethercat-etherlab"
}

func (iface *ethercatEtherlabInterface) StaticInfo() interfaces.StaticInfo {
	return interfaces.StaticInfo{
		Summary:              "allows access to a specific EtherLab EtherCAT master",
		BaseDeclarationSlots: ethercatEtherlabBaseDeclarationSlots,
	}
}

func (iface *ethercatEtherlabInterface) path(ref *interfaces.SlotRef, attrs interfaces.Attrer) (string, error) {
	return verifySlotPathAttribute(ref, attrs, ethercatEtherlabDevicePattern, "slot %q path attribute must be a valid EtherLab EtherCAT master device node")
}

func (iface *ethercatEtherlabInterface) BeforePrepareSlot(slot *snap.SlotInfo) error {
	_, err := iface.path(&interfaces.SlotRef{Snap: slot.Snap.InstanceName(), Name: slot.Name}, slot)
	return err
}

func (iface *ethercatEtherlabInterface) AppArmorConnectedPlug(spec *apparmor.Specification, plug *interfaces.ConnectedPlug, slot *interfaces.ConnectedSlot) error {
	path, err := iface.path(slot.Ref(), slot)
	if err != nil {
		return err
	}
	spec.AddSnippet(fmt.Sprintf("%s rw,", path))
	return nil
}

func (iface *ethercatEtherlabInterface) UDevConnectedPlug(spec *udev.Specification, plug *interfaces.ConnectedPlug, slot *interfaces.ConnectedSlot) error {
	path, err := iface.path(slot.Ref(), slot)
	if err != nil {
		return err
	}
	spec.TagDevice(fmt.Sprintf(`SUBSYSTEM=="EtherCAT", KERNEL=="%s"`, filepath.Base(path)))
	return nil
}

func (iface *ethercatEtherlabInterface) AutoConnect(*snap.PlugInfo, *snap.SlotInfo) bool {
	// Auto-connection is controlled by the declarations.
	return true
}

func init() {
	registerIface(&ethercatEtherlabInterface{})
}
