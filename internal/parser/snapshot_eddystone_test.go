package parser

import (
	"testing"

	"github.com/avaksru/ble2homed/pkg/types"
)

// Снимки разбора Eddystone (service data 0xFEAA), github.com/google/eddystone.
//
//	URL: [0x10][tx power s8][scheme u8][encoded url...]
//	     scheme: 0 http://www. | 1 https://www. | 2 http:// | 3 https://
//	     suffix: 0 .com/ 1 .org/ 2 .edu/ 3 .net/ 4 .info/ 5 .biz/ 6 .gov/ 7 .com 8 .org 9 .edu 10 .net 11 .info 12 .biz 13 .gov
//	     остальные байты (>= 0x0E) вставляются как есть
//	TLM: [0x20][version][vbat u16 BE][temp 8.8 fixed point s16 BE][adv cnt u32][sec cnt u32]

var ed = from("eddystone")

func TestSnapshotEddystone(t *testing.T) {
	cases := []struct {
		name string
		hex  string
		want map[string]snapVal
	}{
		{
			name: "url frame http www",
			hex:  "10 EE 00 62 6C 75 65 62 65 72 72 79", // synthetic vector
			want: map[string]snapVal{
				"eddystone_tx_power": ed(int8(-18), "dBm", "tx_power"),
				"eddystone_url":      ed("http://www.blueberry", "", "url"),
			},
		},
		{
			name: "url frame https with net suffix",
			hex:  "10 E0 03 61 62 68 69 6C 61 73 68 0A", // synthetic vector
			want: map[string]snapVal{
				"eddystone_tx_power": ed(int8(-32), "dBm", "tx_power"),
				"eddystone_url":      ed("https://abhilash.net", "", "url"),
			},
		},
		{
			name: "url frame https www with info suffix",
			hex:  "10 00 01 65 78 61 6D 70 6C 65 0B", // synthetic vector
			want: map[string]snapVal{
				"eddystone_tx_power": ed(int8(0), "dBm", "tx_power"),
				"eddystone_url":      ed("https://www.example.info", "", "url"),
			},
		},
		{
			name: "url frame https www with org slash and path",
			hex:  "10 F8 01 65 78 61 6D 70 6C 65 01 70 61 67 65", // synthetic vector
			want: map[string]snapVal{
				"eddystone_tx_power": ed(int8(-8), "dBm", "tx_power"),
				"eddystone_url":      ed("https://www.example.org/page", "", "url"),
			},
		},
		{
			name: "url frame https with gov suffix",
			hex:  "10 C5 03 74 65 73 74 0D", // synthetic vector
			want: map[string]snapVal{
				"eddystone_tx_power": ed(int8(-59), "dBm", "tx_power"),
				"eddystone_url":      ed("https://test.gov", "", "url"),
			},
		},
		{
			name: "url frame http with literal dot slash",
			hex:  "10 F8 02 62 69 74 2E 6C 79 2F 61 62 63", // synthetic vector
			want: map[string]snapVal{
				"eddystone_tx_power": ed(int8(-8), "dBm", "tx_power"),
				"eddystone_url":      ed("http://bit.ly/abc", "", "url"),
			},
		},
		{
			name: "url frame literal bytes",
			hex:  "10 7F 00 61 62 63 2F 2E 20 7E", // synthetic vector
			want: map[string]snapVal{
				"eddystone_tx_power": ed(int8(127), "dBm", "tx_power"),
				"eddystone_url":      ed("http://www.abc/. ~", "", "url"),
			},
		},
		{
			name: "url frame tx power -128",
			hex:  "10 80 02 61", // synthetic vector
			want: map[string]snapVal{
				"eddystone_tx_power": ed(int8(-128), "dBm", "tx_power"),
				"eddystone_url":      ed("http://a", "", "url"),
			},
		},
		{
			name: "url frame no url",
			hex:  "10 EE", // synthetic vector
			want: one("eddystone_tx_power", ed(int8(-18), "dBm", "tx_power")),
		},
		{
			// NOTE: current behaviour: неизвестная схема (>= 4) — публикуется только tx power.
			name: "url frame unknown scheme",
			hex:  "10 EE 04 61 62", // synthetic vector
			want: one("eddystone_tx_power", ed(int8(-18), "dBm", "tx_power")),
		},
		{
			// NOTE: current behaviour (probable bug): температура TLM читается из байтов 2-3 кадра —
			// это поле напряжения батареи (3000 мВ -> 11.71875 "°C"); само поле
			// температуры (байты 4-5) не используется.
			name: "tlm frame",
			hex:  "20 00 0BB8 1014 00000000 00000000", // synthetic vector
			want: one("eddystone_temp", ed(11.71875, "°C", "temp")),
		},
		{
			name: "tlm frame negative temperature field is ignored",
			hex:  "20 00 0BB8 FF9C 00000000 00000000", // synthetic vector
			want: one("eddystone_temp", ed(11.71875, "°C", "temp")),
		},
		{
			name: "tlm frame negative battery voltage",
			hex:  "20 00 FF9C 1014 00000000 00000000", // synthetic vector
			want: one("eddystone_temp", ed(-0.390625, "°C", "temp")),
		},
		{
			// NOTE: current behaviour: значение 0x8000 в поле напряжения батареи
			// трактуется как «нет датчика» — результат пустой; напряжение и счётчики
			// не публикуются никогда.
			name: "tlm frame battery voltage 0x8000",
			hex:  "20 00 8000 1014 0000000F 00001337", // synthetic vector
			want: nil,
		},
		{
			// NOTE: current behaviour: версия TLM игнорируется.
			name: "tlm frame encrypted version 0x20",
			hex:  "20 20 0BB8 1014 00000000 00000000", // synthetic vector
			want: one("eddystone_temp", ed(11.71875, "°C", "temp")),
		},
		{"uid frame", "00 10 00 11 22 33 44 55 66 77 88 99 AA BB CC DD EE FF 00", nil}, // synthetic vector
		{"tlm frame truncated", "20 00 0BB8 10", nil},                                  // synthetic vector
		{"frame type byte only", "10", nil},                                            // synthetic vector
		{"empty", "", nil},                                                             // synthetic vector
		{"unknown frame type", "30 00 00", nil},                                        // synthetic vector
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			adv := types.Advertisement{ServiceData: []types.ServiceData{{UUID: "FEAA", Data: mustHex(t, c.hex)}}}
			assertSnapshot(t, parseEddystone(adv), c.want)
		})
	}
}

func TestSnapshotEddystoneDispatch(t *testing.T) {
	const url = "10 EE 00 62 6C 75 65 62 65 72 72 79"
	want := map[string]snapVal{
		"eddystone_tx_power": ed(int8(-18), "dBm", "tx_power"),
		"eddystone_url":      ed("http://www.blueberry", "", "url"),
	}
	cases := []struct {
		name string
		adv  types.Advertisement
		cfg  types.BLEConfig
		want map[string]snapVal
	}{
		{"uuid FEAA", shortAdv("FEAA", url), types.BLEConfig{}, want}, // synthetic vector
		{"uuid feaa", shortAdv("feaa", url), types.BLEConfig{}, want}, // synthetic vector
		// NOTE: current behaviour (probable bug): UUID сравнивается целиком (EqualFold "FEAA"), поэтому
		// сервисные данные с 128-битным UUID вида "0000feaa-0000-1000-8000-00805f9b34fb"
		// (форма, которую отдаёт сканер на базе tinygo.org/x/bluetooth) не распознаются.
		{"uuid scanner 128-bit form", serviceAdv("FEAA", url), types.BLEConfig{}, nil},    // synthetic vector
		{"disabled", shortAdv("FEAA", url), types.BLEConfig{DisableEddystone: true}, nil}, // synthetic vector
		{"empty data", shortAdv("FEAA", ""), types.BLEConfig{}, nil},                      // synthetic vector
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			assertSnapshot(t, ParseBLEDataWithBindKey(c.adv, &c.cfg, nil), c.want)
		})
	}
}
