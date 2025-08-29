```
POST   /
    - takes a json object and validates it against the schema

GET    /products
    - lists the products (schemas)

GET    /ui_schema
    - reutrns a ui schema for all the properties of each product

basic object format is
{
    <order schema properties>
    product: {
        <product schema properties>
    }
}
```