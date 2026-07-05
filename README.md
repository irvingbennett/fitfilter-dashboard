# Fitfilter Dashboard

This is a simple repository of all my Garmin activities. I wanted a simple, portable, fast way to identify any off my past gps tracks. 
I added all my activities in .fit file format into the activities directory afer downloading them from my Garmin Connect repository.
The fitfilter.go file will delete all the .fit files that are not proper activities. There are more .fit files that are heart rate and
health information than proper activity files. Then the generate_map_data.go file will take all the filtered .fit files and reduce them
so they can easily load into the index.html file that displays all the tracks in a leaflet.

map_data.json has all the simplified tracks that are displayed together with their details (distance, elevation, duration and such). 
gpx_exports is a directory that contains the complete .gpx file for all the activities.

When you select and activity you have the option of downloading it so you can send it to your Gamin device, or work it with a tool like
ExpertGPS to maybe join it with another activity, or trim it.

The sync_garmin.go and sync_garmin_cookies.go files are supposed to download new .fit activities. They are not reliably working right now.
