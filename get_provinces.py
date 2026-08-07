import json
import os
import urllib.request
import geopandas as gpd
import gpxpy
from shapely.geometry import LineString, Point


def load_track_geometry(file_path):
    """Parses a GPX file and returns a Shapely LineString or Point collection."""
    with open(file_path, "r", encoding="utf-8") as f:
        gpx = gpxpy.parse(f)

    points = []
    for track in gpx.tracks:
        for segment in track.segments:
            for pt in segment.points:
                points.append((pt.longitude, pt.latitude))

    if len(points) > 1:
        return LineString(points)
    elif len(points) == 1:
        return Point(points[0])
    return None


GADM_NAME_MAP = {
    "BocasdelToro": "Bocas del Toro",
    "Chiriquí": "Chiriquí",
    "Coclé": "Coclé",
    "Colón": "Colón",
    "Darién": "Darién",
    "Emberá": "Emberá",
    "Herrera": "Herrera",
    "KunaYala": "Guna Yala",
    "LosSantos": "Los Santos",
    "NgöbeBuglé": "Ngäbe-Buglé",
    "Panamá": "Panamá",
    "PanamáOeste": "Panamá Oeste",
    "Veraguas": "Veraguas",
}


def get_visited_provinces_for_tracks(
    tracks_dir, provinces_geojson_path, province_name_field="NAME_1"
):
    """Intersects track geometries with Panama provincial boundaries.

    Returns a dict mapping track filename -> list of visited province names.
    """
    # Load Panama provinces polygon map (WGS84 EPSG:4326)
    if not os.path.exists(provinces_geojson_path):
        if provinces_geojson_path == "gadm41_PAN_1.json":
            print(f"Boundary file '{provinces_geojson_path}' not found. Downloading from GADM...")
            url = "https://geodata.ucdavis.edu/gadm/gadm4.1/json/gadm41_PAN_1.json"
            try:
                urllib.request.urlretrieve(url, provinces_geojson_path)
                print("Download complete.")
            except Exception as e:
                raise FileNotFoundError(
                    f"Could not download boundaries file from {url}: {e}"
                ) from e
        else:
            raise FileNotFoundError(f"Boundary file '{provinces_geojson_path}' not found.")

    provinces_gdf = gpd.read_file(provinces_geojson_path)

    track_results = {}

    for filename in os.listdir(tracks_dir):
        if not filename.endswith(".gpx"):
            continue

        file_path = os.path.join(tracks_dir, filename)
        geom = load_track_geometry(file_path)

        if geom is None:
            continue

        # Find intersecting province polygons
        intersecting = provinces_gdf[provinces_gdf.geometry.intersects(geom)]

        if not intersecting.empty:
            visited_list = intersecting[province_name_field].tolist()
            normalized_visited = [GADM_NAME_MAP.get(name, name) for name in visited_list]
            track_results[filename] = normalized_visited


    return track_results


def update_visited_provinces_json(
    track_provinces_map,
    all_provinces_list,
    json_output_path="visited_provinces.json",
):
    """Generates or updates the visited_provinces.json summary file."""
    # Determine all unique provinces touched across all tracks
    visited_set = set()
    for provs in track_provinces_map.values():
        visited_set.update(provs)

    # Build the status mapping
    provinces_status = {
        province: {
            "visited": province in visited_set,
            "tracks": [
                track
                for track, prov_list in track_provinces_map.items()
                if province in prov_list
            ],
        }
        for province in all_provinces_list
    }

    output_data = {
        "summary": provinces_status,
        "tracks_detail": track_provinces_map,
    }

    with open(json_output_path, "w", encoding="utf-8") as f:
        json.dump(output_data, f, indent=4, ensure_ascii=False)

    return output_data


# --- Execution Example ---
if __name__ == "__main__":
    PANAMA_PROVINCES = [
        "Bocas del Toro",
        "Chiriquí",
        "Coclé",
        "Colón",
        "Darién",
        "Herrera",
        "Los Santos",
        "Panamá",
        "Panamá Oeste",
        "Veraguas",
        "Emberá",
        "Guna Yala",
        "NasoTjër Di",
        "Ngäbe-Buglé",
    ]

    TRACKS_DIRECTORY = "public/gpx_exports"
    BOUNDARIES_GEOJSON = "gadm41_PAN_1.json"

    # Step 1: Detect visited provinces per track
    results = get_visited_provinces_for_tracks(
        tracks_dir=TRACKS_DIRECTORY,
        provinces_geojson_path=BOUNDARIES_GEOJSON,
        province_name_field="NAME_1",  # Adjust depending on your GeoJSON field name
    )

    # Step 2: Update visited_provinces.json
    update_visited_provinces_json(
        track_provinces_map=results,
        all_provinces_list=PANAMA_PROVINCES,
        json_output_path="visited_provinces.json",
    )