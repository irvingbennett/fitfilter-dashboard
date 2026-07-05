package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
)

// Minimal struct matching Garmin's modern JSON payload signature
type GarminActivity struct {
	ID int64 `json:"activityId"`
}

func main() {
	//cookieStr := os.Getenv("GARMIN_COOKIE")
	cookieStr := "_pin_unauth=dWlkPVlUSmhZakkxTVRJdE5EWXpaaTAwT1RsbExXSTROVGt0TnpjellUZzNZbU5pTURjMA; cto_bundle=Jna-2V9NbFIlMkJ1MXFocVFsQkh2bXJHbXdlMFA0QUxYYUNYYnMyanl2TU5tZ0hUWmJ1cDZ3JTJGWGpjZE1kV1NIaWYwMzgxZGhFV0Z1OXFHUGQ5TjRvZEZ3aXpwbmtqS1hJekowdzhIJTJCRSUyRmhpZDlYQ0xhV0dSZ1FBR0F5VGxnNzZpd215VXhNOVlwMWtRJTJGdUxrUlplVlg5eFB4YUd3JTNEJTNE; notice_preferences=2:; notice_gdpr_prefs=0,1,2:; notice_poptime=1619726400000; cmapi_gtm_bl=; cmapi_cookie_privacy=permit 1,2,3; notice_behavior=none; _hjSessionUser_748865=eyJpZCI6ImYxYjlkZWZkLTVlNjItNTJmMy1iZGViLTdjOTU5YTE4YjI1NiIsImNyZWF0ZWQiOjE3NTAxOTU4ODI2MjAsImV4aXN0aW5nIjp0cnVlfQ==; _uetvid=69f068504bc211f08322df4e471bcb68; _derived_epik=dj0yJnU9Mm9qX0FrWVpBdmE5dU1ib0dibmxqRHo4V19uX3Rxa3Embj1FR1QzUUNwR2dGYUxWZlc3MXJ1T1NRJm09MSZ0PUFBQUFBR2lMejBjJnJtPTEmcnQ9QUFBQUFHaUx6MGMmc3A9Mg; utag_main_v_id=01777d139142009e11dd42b49a3003073001d06b007e8; _pk_id.6.e3f4=35a9edfb6ab53e97.1757461757.; GarminNoCache=true; GARMIN-SSO-GUID=A2F6AABAD311130E37FEC9381E6C8EEBDB0CB92B; GMN_TRACKABLE=1; GARMIN-SSO=1; GARMIN-SSO-CUST-GUID=4920a333-b4af-4ce3-b460-9ef77ab2805a; notice_behavior=none; utag_main__sn=411; _ga=GA1.1.1072488993.1612711171; _ga_1K2WNZ9N3T=GS2.1.s1781794810$o6$g1$t1781794870$j60$l0$h0; CONSENTMGR=consent:true%7Cts:1781794873668; _ga_NDX9XMV4PZ=GS2.1.s1781822927$o1$g1$t1781823030$j27$l0$h0; _cfuvid=ISrzWd5GhdjxmB0.t71kFf4F5YImZ4Xh9hxXmWlzCJQ-1782090798.4384363-1.0.1.1-Yrtt4wZ_EFbO4TiROzH.aBxyKkcj_VBt.AZe17JLYvg; session=Fe26.2*1*d24cb14484aa7d6c6a77f9c976fd244e51628929da0aa28a465e1938bf2dd686*I3LjzA-BqaqgxPjMJEn8qw*VrLuVRFGbco2tI3DCDl4YdhRyrn-GAmi40xHzaTxUnoPV52zTJIY9BOBchfH1e3VeMUrSsx3UWKh90bUpfSvwgQM2rE5DyX7oxSHMC6wmQFMH_T0jW7zhtPID3jGQgEP1AxAl6x9hIbTrhq1kpc6-EZsfndQjnaNIgrXxu3NoEojmTTcAW3kaRnJKtXb1XvjUW8yMhLkZywup3p21n5x3hqDXVl8RBMcc5IrEkAD7e7y6qKRCX7aLUsiMZDRic0bM3hi4zjFi6dRZB96FMVUlVSJY0GOfVr5PK6Pawu9Zscsdv0VNWZhIG9gl5CGRIGWVgp74Xo0iwAFuglpeSY0IfF7nlnX3CkaAT9HQEiiVadl9uDwckfLAB64OGq_2Zy-yQjAwPwQPoL688JZ_TO-TuQibxM75yCMffsPV-SUvsyMMDBDr9fKHUS1_LKlIqA0E0JAT1UFE8kgGz5isenhhMu5XNqpNX91ccSj7JSnNEm4Xl4XtciM-Q5WLp8Hmw6Wg09JNJmMch2zCFnI0DFWEmGFlqERiE6PGi_Ndgil_xW4H8waB2AlI0mLX0_jnMSaw_dwVV2DRVDrw1FbYvx0llyP-G5QZPJwfeyzAcgYNZ9z2P2yGV7v1gZgN4Sut_KrrurRHmWYSMUOAzK3NMTbGNhaxiSN5x4rzYoD6wjSQfrbYft2rDv1W7WtK1rccUEpqLG7T10gsZH3qyNszwKv25qexzPCt_jWFrHae7KmFu5nYang5qjbNt5-nxFytSf_llUlRcV4hUbmWGjk-bh5PdNAdSYvY4s-uJmBsdIZGGyvE3NtyGLpdhGhtR_HyVSQfJQ_mobVzeebpc7OV8XFZuv-fBS_p0O-Uof64rPEu11JwFFrBXCNazkFB1uQqi5eEAekMb0c2pQc3XINlmaFY_t7ON11zrH83w5rNW2VArMPriTvNwiLd395Mjxv_PGZ2iXFIIQhuR4mdRLWTuuLFXCokLiZ0p1x81ZEgEgu2XCbz1W24yvciMTUidneFQpJ4aHs3B_sVk-a46CPbtM7MMdorCNg62Yvjt378x2-u_uPk3JFfy9O_6U0DKAt6Y4tqJ9WKYnGCKiAKbMURxfUMY-GUTaLBn3HWlMrJzUkgO1JAy5HWRlVOTNa-jpTyIQSKL2NUwK9pcynTN_4D3NUpnZXh4lKBmAPCV7WLR485Vz8myljfTEMtsZJzUvODC-hQqUK4slwwDYKAfq_lPcpH8iWsM8hDSZmB8Eto0PG9ZEArynuwWbdlmBBC6HeP0fnfO-w_TBmgfBGEi3pj91oRFGPDksHeRlI6x3dBIP-fudaXx0Z6B_XJAilcCE8zQBdqywkLbhshV0J0SvOHYAjghybwphKcvC7OhLAKk0_OY62-x5z6oQEaSuQL09ca0Z4h7RXLBxO0DrMaX0XmGFqbyTzh9Yu_NqGZzMgElvI1TC7fdslHT3PYGR6a6wnhwabQvK3Yyl96DOC1UzhFEvcEMjVxqHPk2ked-Yd8dPolhLzXBsgZdZmYabxFdiQva1q3WkYxOc3MVFxthbBjwcM8Q3gtBLQqUgt2nmvstTPfHByf0aB9ln2glMAl9MoA92esOEw6wO9DFdLZ2UMJPXYj5ui6MWEgIo7ziSujVcY_oD11D1nAeMmNc6N7qpDKx3fDzNNi78-2dTsLXiNDka5X8JI8lTgg7aj073Qxf8eHgZL_9KtC7ry1yalCr_BQuwjwCUw71HW3Qwxto-ASiBfxqmYvnRfzU18buYNhbpzvw_fuARGLchYtKqDPaFRo_jAc-UTMVH2OLUrwkgsvm_Sya4Z6_UlimmcsxXVk1ctMNx0U94J6HyVTTgF0j57f33Vbg8yuL9rp2IUELwhF8s6j1WukdmEwJqLDnua1aDLF3Avpafb08mmi2EvthJf3m9FAvudnIvF7fvlngfKCxYS-FPv4pB4j2xN3JwoQh3h1PDcsnYe72fzowUAxp-xCkVbxPa90utgeXhf6G1lnPhEq0PSDTDg4mXjg-yIdlWgQE36_xoI4SsZF9mgCl73AN7CvjyCQQLI8WBUdogwgiw-YzArxN1BTPtzWimjmZfAjRc1C0pCmCu3y29UFfTbzTC-e6meZP7NhcOAyUSOoiuPcyx3qDcgqdfOU9b9-RO21GUt6p3P3tmQHi4Vk8YM7nKKclhag2TfEU19QNwsMfL7HdFh7-b7iTiPTcz4jggIbbt8tpBJ5gWOgXS8qsds45Nb8k-amLJ18T5zgHnPW3aAnkymg1JO-jcvY6pT4cr2V0Lsq5uw_WQsC6evNTwypRyRxizcgsz_TnCcyFMBqwt6Woi5c0DeoI1tihPTnyj31ncQeI1dsM5uTXCEw56sYfdhU57E1cjAxjgTfAuWkEapSed7buHBzVh1Ryx75oP7lYRB3WDDAQ85Xt-w2HcN2dim89uRKs_MrOHXSJtePztTq-nmO54V1qP33S1SCLL88GjgcDleIg8mqx5h5hovbr5Wpxu8xkalFthlplk6h_nYRkRAJ_HBdol5x4tA3pp-WdOvbFlTM6SK4CrC26EjH_5-4hZ9ovU6b2vbQQe1oKP2s-FaPrn5OlDATd7fCZp0hx0pMs4pojvuLTIZQk4zUgZC*1789289802728*47ad44ab8f596cf4a13bb05bd913004787f1688000b476fda2ba3064163980e1*x3fe700NO7fZoEvIQaXYADCnpog6yD53mL8ytnXCTRI~2; JWT_WEB=eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJyb2xlcyI6WyI0IiwiNyIsIjgiLCI5IiwiMTEiLCIyOCIsIlJPTEVfR0FSTUlOX1VTRVIiXSwiZXhwIjoxNzgyMDk4MDAyfQ.0rgMB5K7D_0tfaX2wcN6BhBC3n06mRK5SWNJssF5lOY; SESSIONID=YTEwZTY4YTYtNzNhNS00ZmJhLWIzZjgtNjUzNTY5YTgzM2I4; _pk_ref.6.e3f4=%5B%22%22%2C%22%22%2C1782090807%2C%22https%3A%2F%2Fsso.garmin.com%2F%22%5D; _pk_ses.6.e3f4=1; __cflb=02DiuJLbVZHipNWxN8yY4F2auY6PLuBRqWPMidXah7wg8; _ga_DHVMQZ6WGH=GS2.1.s1782090807$o392$g0$t1782090872$j60$l0$h0"

	if cookieStr == "" {
		fmt.Println("Error: Please set your GARMIN_COOKIE environment variable.")
		return
	}

	client := &http.Client{}
	downloadDir := "./incoming"
	_ = os.MkdirAll(downloadDir, 0755)

	// FIX: Pointing to the modern proxy route used by the current Garmin Connect frontend
	apiURL := "https://connect.garmin.com/modern/proxy/activitylist-service/activities/search/activities?limit=20"
	req, _ := http.NewRequest("GET", apiURL, nil)
	req.Header.Set("Cookie", cookieStr)
	req.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/120.0.0.0 Safari/537.36")
	req.Header.Set("NK", "NT") // Required header flag by some Garmin proxy gateways

	resp, err := client.Do(req)
	if err != nil {
		fmt.Printf("Network error: %v\n", err)
		return
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		fmt.Printf("Failed to fetch activity list. Status code: %d\n", resp.StatusCode)
		return
	}

	var activities []GarminActivity
	if err := json.NewDecoder(resp.Body).Decode(&activities); err != nil {
		fmt.Printf("Failed to parse JSON response: %v\n", err)
		return
	}

	fmt.Printf("Found %d recent activities on Garmin Connect.\n", len(activities))

	// Download missing FIT files
	for _, activity := range activities {
		filename := fmt.Sprintf("%d.fit", activity.ID)

		// Check if it's already in your main web dashboard assets
		if _, err := os.Stat(filepath.Join("activities", filename)); err == nil {
			continue
		}
		outPath := filepath.Join(downloadDir, filename)
		if _, err := os.Stat(outPath); err == nil {
			continue
		}

		fmt.Printf("Downloading missing file: %s...\n", filename)

		// FIX: Pointing to the secure, proxy-shielded direct download endpoint
		downloadURL := fmt.Sprintf("https://connect.garmin.com/modern/proxy/download-service/files/activity/%d", activity.ID)
		dlReq, _ := http.NewRequest("GET", downloadURL, nil)
		dlReq.Header.Set("Cookie", cookieStr)
		dlReq.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/120.0.0.0 Safari/537.36")
		dlReq.Header.Set("NK", "NT")

		dlResp, err := client.Do(dlReq)
		if err != nil || dlResp.StatusCode != 200 {
			fmt.Printf("  -> Failed to download activity %d (HTTP %d)\n", activity.ID, dlResp.StatusCode)
			if dlResp != nil {
				dlResp.Body.Close()
			}
			continue
		}

		f, err := os.Create(outPath)
		if err == nil {
			_, _ = io.Copy(f, dlResp.Body)
			f.Close()
			fmt.Printf("  -> Success!\n")
		}
		dlResp.Body.Close()
	}
}
