package schemas

#order: {
	// output value
	id?: string

	title:       string
	description: string

	customer: string

	// "state" tracks the status of the order - measuring fulfillment
	// output values
	state: *"activating" | "active" | "inactive" | "terminating" | "terminated" | "failed"
	progress: ["Order validated", ...string] // at minimum contain "order_validate"

	// this is the ID for the Product. it could be a slug like "connectivity-service" or anything else
	product: string

	order: *false | bool

	properties: {...}

	relationships: *[] | [...]

	history: *[] | [...]

	netbox?: [...string]

}
