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

package builtin_test

import (
	"fmt"

	. "gopkg.in/check.v1"

	"github.com/snapcore/snapd/interfaces"
	"github.com/snapcore/snapd/interfaces/apparmor"
	"github.com/snapcore/snapd/interfaces/builtin"
	"github.com/snapcore/snapd/interfaces/udev"
	"github.com/snapcore/snapd/testutil"
)

type ethercatEtherlabSuite struct {
	iface interfaces.Interface
}

var _ = Suite(&ethercatEtherlabSuite{iface: builtin.MustInterface("ethercat-etherlab")})

const ethercatEtherlabGadgetYaml = `name: gadget
version: 1
type: gadget
slots:
  master:
    interface: ethercat-etherlab
`

const ethercatEtherlabConsumerYaml = `name: consumer
version: 1
apps:
  client:
    command: bin/client
    plugs: [ethercat-etherlab]
  other:
    command: bin/other
`

func (s *ethercatEtherlabSuite) TestNoImplicitSlot(c *C) {
	info := interfaces.StaticInfoOf(s.iface)
	c.Check(info.ImplicitOnCore, Equals, false)
	c.Check(info.ImplicitOnClassic, Equals, false)
}

func (s *ethercatEtherlabSuite) TestSlotPathValidation(c *C) {
	for _, test := range []struct {
		pathAttr string
		error    string
	}{
		{"", `slot "gadget:master" must have a path attribute`},
		{"    path: 1\n", `slot "gadget:master" must have a path attribute`},
		{"    path: /dev/./EtherCAT1\n", `cannot use slot .*`},
		{"    path: /dev/EtherCAT*\n", `slot .* must be a valid EtherLab EtherCAT master device node`},
		{"    path: /dev/EtherCAT1-other\n", `slot .* must be a valid EtherLab EtherCAT master device node`},
		{"    path: /dev/ttyUSB1\n", `slot .* must be a valid EtherLab EtherCAT master device node`},
	} {
		slot, info := MockConnectedSlot(c, ethercatEtherlabGadgetYaml+test.pathAttr, nil, "master")
		plug, _ := MockConnectedPlug(c, ethercatEtherlabConsumerYaml, nil, "ethercat-etherlab")
		context := Commentf("path attribute: %q", test.pathAttr)
		c.Check(interfaces.BeforePrepareSlot(s.iface, info), ErrorMatches, test.error, context)
		appArmor := apparmor.NewSpecification(plug.AppSet())
		c.Check(appArmor.AddConnectedPlug(s.iface, plug, slot), ErrorMatches, test.error, context)
		c.Check(appArmor.SecurityTags(), HasLen, 0, context)
		udevSpec := udev.NewSpecification(plug.AppSet())
		c.Check(udevSpec.AddConnectedPlug(s.iface, plug, slot), ErrorMatches, test.error, context)
		c.Check(udevSpec.Snippets(), HasLen, 0, context)
	}
}

func (s *ethercatEtherlabSuite) TestPolicyUsesSelectedMaster(c *C) {
	plug, _ := MockConnectedPlug(c, ethercatEtherlabConsumerYaml, nil, "ethercat-etherlab")
	for _, device := range []string{"EtherCAT0", "EtherCAT12"} {
		slot, info := MockConnectedSlot(c, ethercatEtherlabGadgetYaml+"    path: /dev/"+device+"\n", nil, "master")
		c.Assert(interfaces.BeforePrepareSlot(s.iface, info), IsNil)

		appArmor := apparmor.NewSpecification(plug.AppSet())
		c.Assert(appArmor.AddConnectedPlug(s.iface, plug, slot), IsNil)
		c.Check(appArmor.SecurityTags(), DeepEquals, []string{"snap.consumer.client"})
		c.Check(appArmor.SnippetForTag("snap.consumer.client"), Equals, "/dev/"+device+" rw,")

		udevSpec := udev.NewSpecification(plug.AppSet())
		c.Assert(udevSpec.AddConnectedPlug(s.iface, plug, slot), IsNil)
		c.Check(udevSpec.Snippets(), HasLen, 2)
		c.Check(udevSpec.Snippets(), testutil.Contains, fmt.Sprintf(`# ethercat-etherlab
SUBSYSTEM=="EtherCAT", KERNEL=="%s", TAG+="snap_consumer_client"`, device))
	}
}
