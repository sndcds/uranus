import os
import requests
import json
from pathlib import Path
from dotenv import load_dotenv

PROJECT_ROOT = Path(__file__).resolve().parent.parent
load_dotenv(PROJECT_ROOT / ".env")

class UranusClient:
    def __init__(self, base_url):
        self.base_url = base_url.rstrip("/")
        self.session = requests.Session()

        self.access_token = None
        self.refresh_token = None

    def _extract_tokens(self, response):
        data = response.json()

        # Support both direct JSON responses and wrapped API responses.
        if "access_token" not in data and isinstance(data.get("data"), dict):
            data = data["data"]

        self.access_token = data["access_token"]
        self.refresh_token = data["refresh_token"]

    def login(self, email, password):
        try:
            response = self.session.post(
                f"{self.base_url}/api/login",
                json={
                    "email": email,
                    "password": password
                },
                timeout=15
            )
        except requests.exceptions.ConnectionError as error:
            self._handle_connection_error(error)
            raise SystemExit(1)

        response.raise_for_status()

        self._extract_tokens(response)

        self.session.cookies.clear()

        print("Login successful")

    def refresh_tokens(self):
        response = self.session.post(
            f"{self.base_url}/api/admin/refresh",
            headers={
                "Authorization": f"Bearer {self.refresh_token}"
            },
            timeout=15
        )

        response.raise_for_status()

        self._extract_tokens(response)

        # Discard cookies set by setAuthCookies().
        self.session.cookies.clear()

        print("Tokens refreshed")

    def request(self, method, endpoint, **kwargs):
        headers = dict(kwargs.pop("headers", {}))
        headers["Authorization"] = f"Bearer {self.access_token}"

        response = self.session.request(
            method,
            f"{self.base_url}{endpoint}",
            headers=headers,
            timeout=15,
            **kwargs
        )

        if response.status_code == 401:
            self.refresh_tokens()

            headers["Authorization"] = f"Bearer {self.access_token}"

            response = self.session.request(
                method,
                f"{self.base_url}{endpoint}",
                headers=headers,
                timeout=15,
                **kwargs
            )

        print(f"HTTP {response.status_code} {response.reason}")

        return response

    def get(self, endpoint, **kwargs):
        return self.request("GET", endpoint, **kwargs)

    def post(self, endpoint, **kwargs):
        return self.request("POST", endpoint, **kwargs)

    def _handle_connection_error(self, error):
        print(f"\nERROR: Could not connect to Uranus API at {self.base_url}")
        print("Make sure the Uranus API server is running.")
        print(f"Details: {error}")

def print_response(response):
    if response is None:
        print("No response received.")
        return

    content_type = response.headers.get("Content-Type", "")

    if not response.content:
        print(f"Empty response (HTTP {response.status_code})")
        return
    elif "application/json" in content_type:
        print_json(response.json())
    elif content_type.startswith("image/"):
        print(f"Image response: {content_type}")
        print(f"Size: {len(response.content)} bytes")
    elif "text/calendar" in content_type:
        print(response.text)
    else:
        print(response.text)

def print_json(data):
    print(json.dumps(data, indent=2, ensure_ascii=False))

def main():
    client = UranusClient(
        base_url="http://localhost:9090"
    )

    client.login(
        email=os.environ["URANUS_EMAIL"],
        password=os.environ["URANUS_PASSWORD"]
    )

    #---------------------------------------------------------------------------
    #  Demo values
    #---------------------------------------------------------------------------

    userUuid = "019d237b-3563-74c6-8085-6d5fc5afb2b3"
    orgUuid = "019d2eed-a25a-7caf-a762-a2a71917c6a1"
    venueUuid = "019f641b-f35f-713e-ade5-0bc69193ffad"
    venueSlug = "volksbad"
    spaceUuid = "019f886b-1e64-73c0-9f95-f7a3634ccb5f"
    eventUuid = "019f1cf8-a328-7a27-ac4b-dc857a710943"
    dateIdentifier = "202710011500"
    dateUuid = "019f1cf9-d088-7342-a7e4-76dd31f052bf"
    countrySlug = "deutschland"
    stateSlug = "schleswig-holstein"
    regionSlug = "flensburg"
    portalIdentifier = "flensburg"
    portalUuid = "019d78bb-3eb2-7a7c-abdd-fb000d5c2d4b"
    displayPresetUuid = "01a00eb1-ee27-703a-ad56-9e4560cf7b9f"
    avatarSize = 64

    response = None

    # response = client.get("/api/server/info")
    # response = client.get("/api/health")

    """
    response = client.post(
        "/api/contact",
        json={
            "name": "Max Mustermann",
            "email": "max@example.com",
            "subject": "Test message",
            "message": "This is a test message."
        }
    )
    """

    # response = client.get("/api/event/release-status-i18n")

    #---------------------------------------------------------------------------
    #  Lookups
    #---------------------------------------------------------------------------

    # response = client.get("/api/event/category-lookup")
    # response = client.get("/api/event/type-genre-lookup?lang=de,da")

    #---------------------------------------------------------------------------
    #  Choosable
    #---------------------------------------------------------------------------

    # response = client.get("/api/choosable-link-types")
    # response = client.get("/api/choosable-venue-types")
    # response = client.get("/api/choosable-space-types")
    # response = client.get("/api/choosable-legal-forms")
    # response = client.get("/api/choosable-license-types")
    # response = client.get("/api/choosable-countries")
    # response = client.get("/api/choosable-states?country=DEU")
    # response = client.get("/api/choosable-languages")
    # response = client.get("/api/choosable-currencies")
    # response = client.get("/api/choosable-event-occasions")
    # response = client.get("/api/choosable-venues?name=*kirche*")
    # response = client.get("/api/choosable-orgs")
    # response = client.get(f"/api/choosable-venues/org/{orgUuid}")
    # response = client.get(f"/api/choosable-spaces/venue/{venueUuid}")
    # response = client.get("/api/choosable-event-genres/event-type/2?lang=da")

    #---------------------------------------------------------------------------
    #  Flags
    #---------------------------------------------------------------------------

    # response = client.get("/api/accessibility/flags")
    # response = client.get("/api/visitor-info/flags")

    #---------------------------------------------------------------------------
    #  User
    #---------------------------------------------------------------------------

    # response = client.get(f"/api/user/{userUuid}/avatar")
    # response = client.get(f"/api/user/{userUuid}/avatar/{avatarSize}")


    #---------------------------------------------------------------------------
    #  Event
    #---------------------------------------------------------------------------

    # response = client.get("/api/events?limit=2&offset=1")

    """
    response = client.post(
        "/api/events/filter",
        json={
            "venue": "*Sound*",
        }
    )
    """

    # response = client.get("/api/events/week?start=2027-10-01")
    # response = client.get("/api/events/type-summary")
    # response = client.get("/api/events/venue-summary")
    # response = client.get("/api/events/geojson?bbox=9.3815,54.7604,9.475,54.8132&limit=3")
    # response = client.get(f"/api/event/{eventUuid}")
    # response = client.get(f"/api/event/{eventUuid}/date/{dateIdentifier}")
    # response = client.get(f"/api/event/{eventUuid}/date/{dateUuid}/ics")

    #---------------------------------------------------------------------------
    #  Venue
    #---------------------------------------------------------------------------

    # response = client.get("/api/venues?name=*kirche*&limit=1&offset=2&bbox=9,54,10,55.6")
    # response = client.get("/api/venues/type-summary?bbox=9,53,10,53.8")
    # response = client.get("/api/venues/geojson?bbox=9.3815,54.7604,9.475,54.8132")
    # response = client.get(f"/api/venue/{venueSlug}")
    # response = client.get(f"/api/venue/slug/{venueSlug}/uuid")
    # response = client.get(f"/api/venue/{venueUuid}/space/{spaceUuid}/label")

    #---------------------------------------------------------------------------
    #  Organization
    #---------------------------------------------------------------------------

    # response = client.get(f"/api/org/{orgUuid}")
    # response = client.get("/api/orgs?search=kirche")

    #---------------------------------------------------------------------------
    #  Portal
    #---------------------------------------------------------------------------

    # response = client.get(f"/api/portal/{portalIdentifier}")
    # response = client.get(f"/api/portal/{portalUuid}/geojson")
    # response = client.get(f"/api/portal/{portalUuid}/geometries")
    # response = client.get(f"/api/portal/{portalUuid}/geometry/select")

    #---------------------------------------------------------------------------
    #  Display Preset
    #---------------------------------------------------------------------------

    # response = client.get(f"/api/display-preset/{displayPresetUuid}?code=1234")

    # response = client.get("/api/geolist/countries")
    # response = client.get(f"/api/geolist/states/{countrySlug}")
    # response = client.get(f"/api/geolist/regions/{countrySlug}/{stateSlug}")
    # response = client.get(f"/api/geolist/region/{countrySlug}/{stateSlug}/{regionSlug}")

    #---------------------------------------------------------------------------
    #  POIs
    #---------------------------------------------------------------------------

    # response = client.get("/api/transport/stations") # Unused

    #---------------------------------------------------------------------------
    #  Exchange
    #---------------------------------------------------------------------------

    # response = client.post("/api/admin/exchange/update")
    response = client.get("/api/exchange/convert?src_currency=DKK&dst_currency=EUR&amount=100")


    #---------------------------------------------------------------------------
    #  Statistics
    #---------------------------------------------------------------------------

    # response = client.get("/api/admin/entry-access/stats?start_date=2020-12-01&mode=hour")

    #---------------------------------------------------------------------------
    #  Admin Endpoints
    #---------------------------------------------------------------------------

    ##############

    # response = client.get("/api/admin/org/list")

    # response = client.get("/api/admin/user/choosable-orgs")
    # response = client.get("/api/admin/org/019d2eed-a25a-7caf-a762-a2a71917c6a1")
    # response = client.get("/api/admin/org/019d2eed-a25a-7caf-a762-a2a71917c6a1/choosable-venues")
    # response = client.get("/api/admin/org/019d2eed-a25a-7caf-a762-a2a71917c6a1/events")

    # response = client.get("/api/admin/event/019f4599-ab08-7868-9f97-8e84eb84aea2")
    # response = client.get("/api/admin/event/019f4599-ab08-7868-9f97-8e84eb84aea2/quality")

    # response = client.get("/api/event/{eventUuid}/date/:dateIdentifier")
    # response = client.get("/api/permissions/list")
    # response = client.get("/api/user/profile")
    # response = client.get("/api/user/profile")
    # response = client.get("/api/user/settings")
    # response = client.get("/api/user/avatar")
    # response = client.get("/api/user/avatar")
    # response = client.get("/api/user/todos")
    # response = client.get("/api/user/todo/:todoId")
    # response = client.get("/api/user/todo")
    # response = client.get("/api/user/todo/:todoId")
    # response = client.get("/api/user/org/:orgUuid/event/notifications")
    # response = client.get("/api/user/choosable-orgs")
    # response = client.get("/api/org/:orgUuid/member/:memberUuid/permissions")
    # response = client.get("/api/org/:orgUuid/member/:memberUuid/permissions")
    # response = client.get("/api/org/create")
    # response = client.get("/api/org/:orgUuid")
    # response = client.get("/api/org/:orgUuid/fields")
    # response = client.get("/api/org/:orgUuid")
    # response = client.get("/api/org/list")
    # response = client.get("/api/org/:orgUuid/venues")
    # response = client.get("/api/org/:orgUuid/events")
    # response = client.get("/api/org/:orgUuid/portals")
    # response = client.get("/api/org/:orgUuid/relations")
    # response = client.get("/api/org/:orgUuid/team")
    # response = client.get("/api/org/:orgUuid/team/invite")
    # response = client.get("/api/org/:orgUuid/team/member/:memberUuid")
    # response = client.get("/api/org/:orgUuid/choosable-venues")
    # response = client.get("/api/org/:orgUuid/partnership-connections")
    # response = client.get("/api/org/partnership-connections-by-user")
    # response = client.get("/api/org/:orgUuid/partner/grants")
    # response = client.get("/api/org/:orgUuid/partner/requests")
    # response = client.get("/api/org/:orgUuid/partner/:partnerUuid/grants")
    # response = client.get("/api/org/:orgUuid/partner/request")
    # response = client.get("/api/org/:orgUuid/partner/request/:partnerUuid/accept")
    # response = client.get("/api/org/:orgUuid/partner/request/:partnerUuid/reject")
    # response = client.get("/api/venue/:venueUuid")
    # response = client.get("/api/venue/create")
    # response = client.get("/api/venue")
    # response = client.get("/api/venue/:venueUuid/fields")
    # response = client.get("/api/venue/:venueUuid")
    # response = client.get("/api/space/:spaceUuid")
    # response = client.get("/api/space/create")
    # response = client.get("/api/space")
    # response = client.get("/api/space/:spaceUuid/fields")
    # response = client.get("/api/space/:spaceUuid")
    # response = client.get("/api/event/{eventUuid}")
    # response = client.get("/api/event/{eventUuid}/quality")
    # response = client.get("/api/event/{eventUuid}/date")
    # response = client.get("/api/event/{eventUuid}/date/:dateUuid")
    # response = client.get("/api/event/{eventUuid}")
    # response = client.get("/api/event/{eventUuid}/date/:dateUuid")
    # response = client.get("/api/event/initial")
    # response = client.get("/api/event/create")
    # response = client.get("/api/event/{eventUuid}/dates")
    # response = client.get("/api/event/{eventUuid}/types")
    # response = client.get("/api/event/{eventUuid}/languages")
    # response = client.get("/api/event/{eventUuid}/links")
    # response = client.get("/api/event/{eventUuid}/fields")
    # response = client.get("/api/event/{eventUuid}/release-status")
    # response = client.get("/api/event/{eventUuid}/description")
    # response = client.get("/api/event/{eventUuid}/summary")
    # response = client.get("/api/event/{eventUuid}/participation-infos")
    # response = client.get("/api/portal/:portalUuid")
    # response = client.get("/api/portal/create")
    # response = client.get("/api/portal/:portalUuid/fields")
    # response = client.get("/api/portal/:portalUuid/filter")
    # response = client.get("/api/portal/:portalUuid/style")
    # response = client.get("/api/portal/:portalUuid/header")
    # response = client.get("/api/portal/:portalUuid/footer")
    # response = client.get("/api/org/:orgUuid/favorite-lists")
    # response = client.get("/api/favorite-list/create")
    # response = client.get("/api/favorite-list/toggle-event-date")
    # response = client.get("/api/favorite-list/check-event-date")

    print_response(response)


if __name__ == "__main__":
    main()
