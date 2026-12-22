-- Neon: run this file before deploying the Go changes. Safe to re-run.
BEGIN;
ALTER TABLE properties ADD COLUMN IF NOT EXISTS pet_friendly boolean;
-- The demo has positive evidence only. Missing amenity 11 does not prove a ban.
UPDATE properties p SET pet_friendly=true
WHERE pet_friendly IS NULL AND EXISTS (
 SELECT 1 FROM property_amenities a WHERE a.property_id=p.property_id AND a.amenity_id=11
);

CREATE TABLE IF NOT EXISTS api_property_types (
 id integer PRIMARY KEY CHECK(id>0),
 name text NOT NULL UNIQUE
);
-- Demo mapping. Change these to the upstream IDs when known.
INSERT INTO api_property_types(id,name) VALUES
 (1,'Hotel'),(2,'Apartment'),(3,'Villa'),(4,'Resort'),(5,'House'),(6,'Condo')
ON CONFLICT DO NOTHING;

CREATE OR REPLACE FUNCTION get_category_details_filtered(input_slug text, filters jsonb DEFAULT '{}'::jsonb)
RETURNS json LANGUAGE sql STABLE AS $fn$
WITH args AS (
 SELECT coalesce((filters->>'items')::boolean,false) AS show_items,
        coalesce((filters->>'limit')::int,20) AS page_size,
        filters->>'cursor' AS after_id,
        (filters->>'pet_friendly')::boolean AS pet,
        (filters->>'eco_friendly')::boolean AS eco,
        (filters->>'guests')::int AS guests,
        (filters->>'min_price')::numeric AS low_price,
        (filters->>'max_price')::numeric AS high_price,
        ARRAY(SELECT value::int FROM jsonb_array_elements_text(filters->'amenities')) AS amenities,
        ARRAY(SELECT value::int FROM jsonb_array_elements_text(filters->'property_type')) AS types
), searched AS (
 SELECT location_id,latitude,longitude FROM locations
 WHERE slug=replace(input_slug,':','/')
), candidates AS (
 SELECT p.property_id,p.review_score,p.updated_at,
 CASE WHEN NOT f.show_items THEN true ELSE
   (f.pet IS NULL OR p.pet_friendly=f.pet)
   AND (f.eco IS NULL OR p.eco_friendly=f.eco)
   AND (f.guests IS NULL OR p.occupancy>=f.guests)
   AND (f.low_price IS NULL OR p.price>=f.low_price)
   AND (f.high_price IS NULL OR p.price<=f.high_price)
   AND (cardinality(f.types)=0 OR EXISTS (
      SELECT 1 FROM api_property_types t
      WHERE t.name=p.property_type AND t.id=ANY(f.types)))
   AND NOT EXISTS (
      SELECT 1 FROM unnest(f.amenities) want(id)
      WHERE NOT EXISTS (
         SELECT 1 FROM property_amenities a
         WHERE a.property_id=p.property_id AND a.amenity_id=want.id))
 END AS matched
 FROM searched s JOIN location_closure lc ON lc.ancestor_id=s.location_id
 JOIN properties p ON p.location_id=lc.descendant_id
 CROSS JOIN args f
), stats AS (
 SELECT count(*) FILTER(WHERE matched) AS total,
        coalesce(round(avg(review_score),2),0) AS rating, max(updated_at) AS latest
 FROM candidates
), window_ids AS (
 SELECT c.property_id FROM candidates c CROSS JOIN args f
 WHERE f.show_items AND c.matched
 AND (f.after_id IS NULL OR c.property_id COLLATE "C" > f.after_id COLLATE "C")
 ORDER BY c.property_id COLLATE "C"
 LIMIT (SELECT page_size+1 FROM args)
), page AS (
 SELECT property_id FROM window_ids ORDER BY property_id COLLATE "C"
 LIMIT (SELECT page_size FROM args)
), details AS (
 SELECT p.property_id,jsonb_build_object(
  'ID',p.property_id,'Feed',p.feed,
  'GeoInfo',jsonb_build_object(
    'Categories',g.categories,'City',g.city,'Country',g.country,'CountryCode',g.code,
    'Display',concat_ws(', ',g.city,g.abbr,g.country),'LocationID',p.location_id::text,
    'Lat',p.latitude::text,'Lng',p.longitude::text,
    'DistanceFromCenter',CASE WHEN p.latitude IS NOT NULL AND p.longitude IS NOT NULL
    AND s.latitude IS NOT NULL AND s.longitude IS NOT NULL THEN
    round((6371*acos(least(1.0,greatest(-1.0,
      cos(radians(s.latitude))*cos(radians(p.latitude))*cos(radians(p.longitude-s.longitude))
      +sin(radians(s.latitude))*sin(radians(p.latitude))
    ))))::numeric,2)::text || ' km' END),
  'Property',jsonb_build_object(
    'Amenities',coalesce(am.all_names,'{}'::jsonb),
    'TopListedAmenities',coalesce(am.ranked,'[]'::jsonb),
    'Counts',jsonb_build_object('Bedroom',p.bedroom,'Bathroom',p.bathroom,
      'Reviews',p.reviews,'Occupancy',p.occupancy),
    'EcoFriendly',p.eco_friendly,'FeatureImage',p.feature_image,'Price',p.price,
    'PropertyName',p.property_name,'PropertySlug',p.property_slug,'PropertyType',p.property_type,
    'ReviewScore',p.review_score,'RoomSize',p.room_size,'StarRating',p.star_rating,
    'UpdatedAt',to_char(p.updated_at AT TIME ZONE 'UTC','YYYY-MM-DD"T"HH24:MI:SS.US"+00:00"')),
  'Partner',CASE WHEN pp.property_id IS NULL THEN '{}'::jsonb ELSE
    jsonb_build_object('ID',pp.partner_id,'PropertyType',pp.property_type,'URL',pp.url) END
 ) AS item
 FROM page b JOIN properties p USING(property_id)
 CROSS JOIN searched s
 LEFT JOIN property_partners pp ON pp.property_id=p.property_id
 CROSS JOIN LATERAL (
   SELECT jsonb_agg(jsonb_build_object('Name',l.name,'Slug',l.slug,'Type',l.type,
     'Display',string_to_array(l.slug,'/'),'LocationID',l.location_id::text)
     ORDER BY lc.depth DESC) AS categories,
     (array_agg(l.name ORDER BY lc.depth) FILTER(WHERE l.type='city'))[1] AS city,
     (array_agg(l.name ORDER BY lc.depth) FILTER(WHERE l.type='country'))[1] AS country,
     (array_agg(l.country_code ORDER BY lc.depth) FILTER(WHERE l.type='country'))[1] AS code,
     (array_agg(l.state_abbr ORDER BY lc.depth) FILTER(WHERE l.type='state'))[1] AS abbr
   FROM location_closure lc JOIN locations l ON l.location_id=lc.ancestor_id
   WHERE lc.descendant_id=p.location_id
 ) g
 CROSS JOIN LATERAL (
   SELECT jsonb_object_agg(a.amenity_id::text,a.name) AS all_names,
     jsonb_agg(jsonb_build_object('ID',a.amenity_id::text,'Name',a.name)
       ORDER BY pa.top_rank) FILTER(WHERE pa.top_rank IS NOT NULL) AS ranked
   FROM property_amenities pa JOIN amenities a USING(amenity_id)
   WHERE pa.property_id=p.property_id
 ) am
)
SELECT order_response_json(get_geo_info(input_slug)::jsonb || jsonb_build_object(
 'Result',jsonb_build_object(
   'Count',st.total,
   'Items',coalesce((SELECT jsonb_agg(item ORDER BY property_id COLLATE "C") FROM details),'[]'::jsonb),
   'AverageRating',st.rating,
   'UpdatedAt',to_char(st.latest AT TIME ZONE 'UTC','YYYY-MM-DD"T"HH24:MI:SS.US"+00:00"')
 ) || CASE WHEN (SELECT count(*) FROM window_ids)>f.page_size THEN
   jsonb_build_object('NextCursor',(SELECT max(property_id COLLATE "C") FROM page))
   ELSE '{}'::jsonb END
)) FROM searched CROSS JOIN stats st CROSS JOIN args f;
$fn$;
COMMIT;
