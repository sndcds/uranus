# Roadmap

## Points of Interest (POIs)

**Status:** Planned

**Goals:**
- Introduce a generic POI data model, independent of cultural venues and spaces.
- Store geographic locations using PostGIS.
- Support categories such as bus stops, train stations, car parking and bicycle parking.
- Provide API endpoints for querying POIs by geographic area and category.
- Enable importing external data from sources such as OpenStreetMap and regional open-data providers.




## Currency Conversion

**Status:** Planned

**Goals:**
- Use the existing `exchange_rate` table to calculate currency conversions.
- Provide API endpoints to convert amounts between supported currencies, e.g. 100 DKK to EUR.
- Use the stored exchange rates for the requested date, with support for historical conversions.

