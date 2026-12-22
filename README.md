# Property API

A REST API for hierarchical location-based property search, built with
**Go**, **Beego**, and **PostgreSQL**.

The API supports location subtree searches, property filtering,
cursor-based pagination, amenities, property types, and structured
location metadata.

**Infrastructure**

-   PostgreSQL: Neon
-   API hosting: Render
-   Source control: GitHub
-   Production API: `https://limon-property-api.onrender.com`

------------------------------------------------------------------------

## Architecture

``` text
Client
  ↓
Router
  ↓
Controller
  ↓
Service
  ↓
Repository
  ↓
Neon PostgreSQL
```

### Project Structure

``` text
property-api/
├── conf/
│   └── app.conf
├── controllers/
├── database/
├── models/
├── repositories/
├── routers/
├── services/
├── sql/
├── main.go
├── go.mod
└── go.sum
```

  ---------------------------------------------------------------------
  Layer                              Responsibility
  ---------------------------------- ----------------------------------
  Router                             Maps HTTP routes to controllers

  Controller                         Handles HTTP input and output

  Service                            Validates query parameters and
                                     applies application logic

  Repository                         Executes PostgreSQL
                                     queries/functions

  Database                           Stores locations, hierarchy,
                                     properties, amenities, and related
                                     data
  ---------------------------------------------------------------------

------------------------------------------------------------------------

## Live API

**Production:**  
https://limon-property-api.onrender.com

**San Francisco Example:**  
https://limon-property-api.onrender.com/v1/category/details/usa:california:san-francisco



# Local Development

## Requirements

-   Go
-   PostgreSQL connection string for the Neon database
-   `curl`
-   `jq` for formatted JSON output

## 1. Clone the Repository

``` bash
git clone git@github.com:akms-limon/property-api.git
cd property-api
```

## 2. Configure the Database

The application connects to PostgreSQL through `DATABASE_URL`., copy the `.env.example` paste the postgree database url.

``` bash
DATABASE_URL="postgresql://..."
```

Do not commit the real database connection string to Git.

## 3. Install Dependencies

``` bash
go mod download
```

## 4. Run the API

``` bash
go run .
```

The API can then be tested from another terminal using the local server
address configured by the application.

The examples below assume:

``` text
http://localhost:8080
```

Set a shell variable:

``` bash
BASE="http://localhost:8080/v1/category/details/usa:california:san-francisco"
```

------------------------------------------------------------------------

# Local API Verification

## Location Response Without Property Items

``` bash
curl -s "http://localhost:8080/v1/category/details/usa:california:san-francisco" | jq
```

Expected behavior:

-   location metadata is returned
-   `Result.Count` contains the number of properties in the location
    subtree
-   `Result.Items` is empty

## Property Items

``` bash
curl -s "http://localhost:8080/v1/category/details/usa:california:san-francisco?items=1" \
| jq '{Count: .Result.Count, ItemsLength: (.Result.Items|length), NextCursor: .Result.NextCursor}'
```

For the current San Francisco demo dataset:

``` json
{
  "Count": 35,
  "ItemsLength": 20,
  "NextCursor": "BC-102001"
}
```

## Limit

``` bash
curl -s "http://localhost:8080/v1/category/details/usa:california:san-francisco?items=1&limit=5" \
| jq '{
  Count: .Result.Count,
  ItemsLength: (.Result.Items|length),
  IDs: [.Result.Items[].ID],
  NextCursor: .Result.NextCursor
}'
```

The total `Count` remains independent of the page size.

## Cursor Pagination

``` bash
curl -s "http://localhost:8080/v1/category/details/usa:california:san-francisco?items=1&limit=5&cursor=BC-101001" \
| jq '{
  Count: .Result.Count,
  ItemsLength: (.Result.Items|length),
  IDs: [.Result.Items[].ID],
  NextCursor: .Result.NextCursor
}'
```

The next page continues after the cursor and does not repeat items from
the previous page.

## Pet-Friendly Filter

``` bash
curl -s "http://localhost:8080/v1/category/details/usa:california:san-francisco?items=1&pet_friendly=true" \
| jq '{
  Count: .Result.Count,
  ItemsLength: (.Result.Items|length),
  Items: [.Result.Items[] | {
    ID: .ID,
    PetFriendly: .Property.Amenities["11"]
  }]
}'
```

Non-pet-friendly:

``` bash
curl -s "http://localhost:8080/v1/category/details/usa:california:san-francisco?items=1&pet_friendly=false" \
| jq '{
  Count: .Result.Count,
  ItemsLength: (.Result.Items|length),
  Invalid: [.Result.Items[] |
    select(.Property.Amenities["11"] != null) | .ID]
}'
```

## Eco-Friendly Filter

``` bash
curl -s "http://localhost:8080/v1/category/details/usa:california:san-francisco?items=1&eco_friendly=true" \
| jq '{
  Count: .Result.Count,
  ItemsLength: (.Result.Items|length),
  Items: [.Result.Items[] | {
    ID: .ID,
    EcoFriendly: .Property.EcoFriendly
  }]
}'
```

## Guest Capacity

``` bash
curl -s "http://localhost:8080/v1/category/details/usa:california:san-francisco?items=1&guests=8" \
| jq '{
  Count: .Result.Count,
  ItemsLength: (.Result.Items|length),
  Items: [.Result.Items[] | {
    ID: .ID,
    Occupancy: .Property.Counts.Occupancy
  }]
}'
```

Every returned property must have `Occupancy >= 8`.

## Price Range

``` bash
curl -s "http://localhost:8080/v1/category/details/usa:california:san-francisco?items=1&min_price=100&max_price=250" \
| jq '{
  Count: .Result.Count,
  ItemsLength: (.Result.Items|length),
  Items: [.Result.Items[] | {
    ID: .ID,
    Price: .Property.Price
  }]
}'
```

Price boundaries are inclusive.

## Amenities

``` bash
curl -s "http://localhost:8080/v1/category/details/usa:california:san-francisco?items=1&amenities=10,27" \
| jq '{
  Count: .Result.Count,
  ItemsLength: (.Result.Items|length),
  Items: [.Result.Items[] | {
    ID: .ID,
    Amenity10: .Property.Amenities["10"],
    Amenity27: .Property.Amenities["27"]
  }]
}'
```

When multiple amenity IDs are supplied, a property must contain all
requested amenities.

## Property Types

``` bash
curl -s "http://localhost:8080/v1/category/details/usa:california:san-francisco?items=1&property_type=1-2-4" \
| jq '{
  Count: .Result.Count,
  ItemsLength: (.Result.Items|length),
  Items: [.Result.Items[] | {
    ID: .ID,
    Type: .Property.PropertyType
  }]
}'
```

## Combined Filters

``` bash
curl -s "http://localhost:8080/v1/category/details/usa:california:san-francisco?items=1&pet_friendly=true&eco_friendly=true&guests=2&min_price=100&max_price=250&amenities=10,27&property_type=1-2-4-5" \
| jq '{
  Count: .Result.Count,
  ItemsLength: (.Result.Items|length),
  Items: [.Result.Items[] | {
    ID: .ID,
    Type: .Property.PropertyType,
    Price: .Property.Price,
    Occupancy: .Property.Counts.Occupancy,
    EcoFriendly: .Property.EcoFriendly,
    PetFriendly: .Property.Amenities["11"]
  }]
}'
```

Different filter groups are combined with `AND`.

## Validation

Invalid values return HTTP `400`.

``` bash
curl -s -w '\nHTTP_STATUS:%{http_code}\n' "http://localhost:8080/v1/category/details/usa:california:san-francisco?items=1&limit=101"
curl -s -w '\nHTTP_STATUS:%{http_code}\n' "http://localhost:8080/v1/category/details/usa:california:san-francisco?items=1&guests=51"
curl -s -w '\nHTTP_STATUS:%{http_code}\n' "http://localhost:8080/v1/category/details/usa:california:san-francisco?items=1&pet_friendly=abc"
curl -s -w '\nHTTP_STATUS:%{http_code}\n' "http://localhost:8080/v1/category/details/usa:california:san-francisco?items=1&min_price=500&max_price=100"
curl -s -w '\nHTTP_STATUS:%{http_code}\n' "http://localhost:8080/v1/category/details/usa:california:san-francisco?items=1&random_filter=123"
```

------------------------------------------------------------------------

# Database Design

The PostgreSQL database is hosted on **Neon**.

The central data model consists of:

-   locations
-   location hierarchy relationships
-   location closure relationships
-   properties
-   amenities
-   property/amenity relationships
-   property partner data

The location model is designed to support searches at any hierarchy
level without limiting properties to the exact searched location.

------------------------------------------------------------------------

## Location Hierarchy

The hierarchy is represented as:

``` text
Country
└── State
    └── City
        └── Neighborhood
```

Example:

``` text
USA
└── California
    └── San Francisco
        ├── Fisherman's Wharf
        └── Union Square
```

Each location has a direct parent relationship through
`locations.parent_id`.

Example:

  Location            Type           Parent
  ------------------- -------------- ---------------
  USA                 country        `NULL`
  California          state          USA
  San Francisco       city           California
  Fisherman's Wharf   neighborhood   San Francisco
  Union Square        neighborhood   San Francisco

Conceptually:

``` text
locations.parent_id → locations.location_id
```

This stores the direct tree structure.

------------------------------------------------------------------------

## Closure Table

The API also maintains a `location_closure` table.

It stores every known ancestor-to-descendant relationship:

``` text
location_closure
├── ancestor_id
├── descendant_id
└── depth
```

For this hierarchy:

``` text
USA
└── California
    └── San Francisco
        └── Fisherman's Wharf
```

the closure relationships are conceptually:

  Ancestor            Descendant            Depth
  ------------------- ------------------- -------
  USA                 USA                       0
  USA                 California                1
  USA                 San Francisco             2
  USA                 Fisherman's Wharf         3
  California          California                0
  California          San Francisco             1
  California          Fisherman's Wharf         2
  San Francisco       San Francisco             0
  San Francisco       Fisherman's Wharf         1
  Fisherman's Wharf   Fisherman's Wharf         0

### Depth

`depth = 0` represents the location itself.

``` text
San Francisco → San Francisco
```

`depth = 1` represents a direct child.

``` text
San Francisco → Fisherman's Wharf
```

Higher depth values represent deeper descendants.

The self relationship is important because a subtree search must include
both:

-   properties assigned directly to the searched location
-   properties assigned to descendant locations

------------------------------------------------------------------------

## Maintaining Closure Relationships

When a location is added, the closure-table logic maintains:

1.  the location's self relationship
2.  the relationship from every ancestor of its parent to the new
    location

For example, adding Fisherman's Wharf under San Francisco produces:

``` text
Fisherman's Wharf → Fisherman's Wharf   depth 0
San Francisco     → Fisherman's Wharf   depth 1
California        → Fisherman's Wharf   depth 2
USA               → Fisherman's Wharf   depth 3
```

The project uses database-side closure maintenance so these
relationships are available directly during search.

------------------------------------------------------------------------

## Location Subtree Search

A request such as:

``` text
usa:california:san-francisco
```

is mapped to the database slug:

``` text
usa/california/san-francisco
```

After San Francisco is resolved, its subtree can be selected through
`location_closure`.

Conceptually:

``` sql
SELECT descendant_id
FROM location_closure
WHERE ancestor_id = <san_francisco_id>;
```

The result includes San Francisco itself and its descendants:

``` text
San Francisco
Fisherman's Wharf
Union Square
...
```

Property retrieval can then use those location IDs:

``` sql
SELECT p.*
FROM properties p
JOIN location_closure lc
  ON lc.descendant_id = p.location_id
WHERE lc.ancestor_id = <searched_location_id>;
```

This is why searching for San Francisco can return a property stored
under Fisherman's Wharf or Union Square.

The same mechanism works for country, state, city, and neighborhood
searches.

------------------------------------------------------------------------

## Ancestor Lookup

Closure relationships also support ancestor lookup.

For Fisherman's Wharf, the hierarchy is:

``` text
USA
→ California
→ San Francisco
→ Fisherman's Wharf
```

This relationship is used when building hierarchical location
information such as:

-   breadcrumbs
-   ancestor IDs
-   location categories
-   display paths

------------------------------------------------------------------------

## Properties and Locations

Properties reference their assigned location:

``` text
properties.location_id → locations.location_id
```

Example:

``` text
San Francisco search
├── Property A → San Francisco
├── Property B → Fisherman's Wharf
└── Property C → Union Square
```

All three properties belong to the San Francisco subtree and can
therefore be returned by the same search.

------------------------------------------------------------------------

## Amenities

Properties and amenities use a separate relationship.

Example amenities:

``` text
10 → Parking
11 → Pet Friendly
27 → EV Charge Station
```

An API response can expose them as:

``` json
{
  "10": "Parking",
  "11": "Pet Friendly",
  "27": "EV Charge Station"
}
```

For:

``` text
amenities=10,27
```

the property must have:

``` text
Parking AND EV Charge Station
```

------------------------------------------------------------------------

# API Reference

## Category Details

``` http
GET /v1/category/details/:location
```

Example:

``` http
GET /v1/category/details/usa:california:san-francisco
```

The endpoint is public and currently does not require an API key.

If `items` is omitted, property items are included by default. Use
`items=0` or `items=false` only when a metadata-only response is
required.

------------------------------------------------------------------------

## Query Parameters

  -----------------------------------------------------------------------
  Parameter               Description             Rules
  ----------------------- ----------------------- -----------------------
  `items`                 Include property items  `0`, `1`, `false`,
                                                  `true`; default `false`

  `limit`                 Maximum items per page  `1..100`; default `20`

  `cursor`                Continue after a        Maximum 100 bytes
                          property ID             

  `pet_friendly`          Pet-friendly filter     `true` or `false`

  `eco_friendly`          Eco-friendly filter     `true` or `false`

  `guests`                Minimum occupancy       `1..50`

  `min_price`             Minimum price           Non-negative decimal

  `max_price`             Maximum price           Non-negative decimal

  `amenities`             Required amenity IDs    Comma-separated
                                                  positive IDs; maximum
                                                  100

  `property_type`         Allowed property type   Hyphen-separated
                          IDs                     positive IDs; maximum
                                                  100
  -----------------------------------------------------------------------

Unsupported query parameters are rejected.

------------------------------------------------------------------------

## Filter Semantics

Different filter groups use `AND`.

``` text
pet_friendly
AND eco_friendly
AND guests
AND price range
AND amenities
AND property type
```

Multiple amenities use `ALL` semantics.

``` text
amenities=10,27
→ amenity 10 AND amenity 27
```

Multiple property types use `ANY` semantics.

``` text
property_type=1-2-4
→ type 1 OR type 2 OR type 4
```

Current property type mapping:

    ID Type
  ---- -----------
     1 Hotel
     2 Apartment
     3 Villa
     4 Resort
     5 House
     6 Condo

------------------------------------------------------------------------

## Count and Pagination Semantics

`Result.Count` represents the total number of matching properties.

It is not the number of properties in the current page.

Example:

``` text
Count       = 35
limit       = 5
ItemsLength = 5
```

Applying a filter changes `Count` to the total number of properties
matching that filter.

A cursor changes the current page but does not change the total matching
count.

------------------------------------------------------------------------

## Response

Top-level structure:

``` json
{
  "GeoInfo": {},
  "Result": {}
}
```

`GeoInfo` contains location information such as:

``` text
Breadcrumbs
Center
City
Country
CountryCode
Display
LocationID
Lat
Lng
LocationSlug
LocationType
ShortName
Name
State
Ancestors
LocationList
```

`Result` contains:

``` text
Count
Items
AverageRating
UpdatedAt
NextCursor
```

A property item contains:

``` text
ID
Feed
GeoInfo
Property
Partner
```

------------------------------------------------------------------------

# HTTP Status Codes

    Status Meaning
  -------- -----------------------------------
     `200` Successful request
     `400` Invalid query parameter or filter
     `404` Location not found
     `500` Internal server error
     `504` Database/service timeout

------------------------------------------------------------------------

# Tests

Run all tests:

``` bash
go test ./...
```

Run coverage:

``` bash
go test ./... -cover
```

Generate a coverage profile:

``` bash
go test ./... -coverprofile=coverage.out
```

Open the HTML coverage report:

``` bash
go tool cover -html=coverage.out
```

Latest verified package coverage:

``` text
controllers   100.0%
services       98.6%
database       31.8%
```

The current test suite verifies controller behavior, filter validation,
service behavior, error handling, and database configuration paths.

------------------------------------------------------------------------

# Deployment

The application is deployed on **Render** and connects to the PostgreSQL
database hosted on **Neon**.

``` text
GitHub
  ↓
Render
  ↓
Property API
  ↓
Neon PostgreSQL
```

Production base URL:

``` text
https://limon-property-api.onrender.com
```

The production environment requires:

``` text
DATABASE_URL
```

------------------------------------------------------------------------

# Production Verification

Bare endpoint (items are included by default):

``` bash
curl -s "https://limon-property-api.onrender.com/v1/category/details/usa:california:san-francisco" \
| jq '{
  Count: .Result.Count,
  ItemsLength: (.Result.Items|length),
  NextCursor: .Result.NextCursor
}'
```

To request metadata without property items:

``` bash
curl -s "https://limon-property-api.onrender.com/v1/category/details/usa:california:san-francisco?items=0" | jq
```

The same requests used locally can be executed against Render.

``` bash
BASE="https://limon-property-api.onrender.com/v1/category/details/usa:california:san-francisco"
```

Example:

``` bash
curl -s "http://localhost:8080/v1/category/details/usa:california:san-francisco?items=1&limit=5" \
| jq '{
  Count: .Result.Count,
  ItemsLength: (.Result.Items|length),
  IDs: [.Result.Items[].ID],
  NextCursor: .Result.NextCursor
}'
```

------------------------------------------------------------------------

# Repository

``` text
https://github.com/akms-limon/property-api
```
