package schemas

#layer2: {
	name:         string
	openstack:    #os_connectivity.#LAB | #os_connectivity.#PROD
	public_vlan:  #osnetwork.vlan
	private_vlan: #osnetwork.vlan
}
