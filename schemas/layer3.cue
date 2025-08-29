package schemas

#layer3: {
	openstack:    #os_connectivity.#LAB | #os_connectivity.#PROD
	route_leaks:  [...string] | *[]
	service_name: string
	service_rt:   string
	subnet:       string
	vlan:         #osnetwork.vlan
	vpn_type:     "full_mesh" | "half_mesh" | "private_sip"
}
