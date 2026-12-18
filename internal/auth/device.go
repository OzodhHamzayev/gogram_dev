package auth

import "strings"

// deviceName User-Agent'dan "Chrome · Linux" kabi o'qiladigan nom yasaydi.
// Faqat "Faol sessiyalar" ro'yxatida ko'rsatish uchun; bazaga hech narsa yozmaydi.
func deviceName(ua string) string {
	if ua == "" {
		return "Unknown device"
	}

	// Tartib muhim: aniqroq belgi oldin, chunki Edge/Opera UA'sida "Chrome/",
	// Chrome UA'sida esa "Safari/" ham bor.
	browser := ""
	switch {
	case strings.Contains(ua, "Edg"): // [Claude] "Edg/" (desktop), "EdgA/" (Android), "EdgiOS/" (iPhone)
		browser = "Edge"
	case strings.Contains(ua, "OPR/"):
		browser = "Opera"
	case strings.Contains(ua, "Chrome/"), strings.Contains(ua, "CriOS/"): // [Claude] CriOS = iPhone'dagi Chrome
		browser = "Chrome"
	case strings.Contains(ua, "Firefox/"), strings.Contains(ua, "FxiOS/"): // [Claude] FxiOS = iPhone'dagi Firefox
		browser = "Firefox"
	case strings.Contains(ua, "Safari/"):
		browser = "Safari"
	}
	// [Claude] default "Unknown" olib tashlandi: aks holda pastdagi
	// `browser == "" && os == ""` sharti hech qachon true bo'lmasdi
	// va "Unknown · Unknown" chiqardi.

	// Tartib muhim: iPhone UA'sida "Mac OS X", Android UA'sida "Linux" ham bor.
	os := ""
	switch {
	case strings.Contains(ua, "iPhone"): // [Claude] iPhone va iPad ajratildi ("Safari · iPhone" talabi bo'yicha)
		os = "iPhone"
	case strings.Contains(ua, "iPad"):
		os = "iPad"
	case strings.Contains(ua, "Android"):
		os = "Android"
	case strings.Contains(ua, "Windows"):
		os = "Windows"
	case strings.Contains(ua, "Mac OS X"):
		os = "macOS"
	case strings.Contains(ua, "CrOS"): // [Claude] ChromeOS — UA'sida "Linux" yo'q, alohida tekshiriladi
		os = "ChromeOS"
	case strings.Contains(ua, "Linux"):
		os = "Linux"
	}

	// [Claude] faqat bittasi topilgan holat qo'shildi (avval "Chrome · " kabi chala matn chiqardi).
	switch {
	case browser != "" && os != "":
		return browser + " · " + os
	case browser != "":
		return browser
	case os != "":
		return os
	default:
		return "Unknown device"
	}
}
