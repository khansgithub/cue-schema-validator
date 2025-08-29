package schemas

import (
	"strings"
)

#osnetwork: {
	network_name: ("\(vlan)" + "_" + strings.Split(project, ".")[0] + "_" + project_network_type + "_" + fabric)
	vlan:         int | *-1

	network_type: "vlan" | "flat" //  ??

	project_network_type: #os_connectivity.network_type

	openstack: #os_connectivity.#LAB | #os_connectivity.#PROD

	action:  "create" | "delete"
	project: #os_connectivity.project

	fabric:    #os_connectivity.fabric
	subnets:   [...#subnet] | *[]
	rbacrules: [...#rbac_rule] | *[]

	#subnet: {
		subnet_name:  string
		cidr:         string
		gateway:      string
		dhcp_enabled: bool
		dhcp_pool:    [...]
		nameservers?: [...string]
	}

	#rbac_rule: {
		target_project: string
		policy:         "access_as_external" | "access_as_shared"
	}

	openstack_network_id?: string

	#key: {
		order_id: #order.id
	}
}
