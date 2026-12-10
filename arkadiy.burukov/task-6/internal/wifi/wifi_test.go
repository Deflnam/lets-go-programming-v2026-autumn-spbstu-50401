package wifi_test

import (
	"errors"
	"net"
	"testing"

	"github.com/Deflnam/task-6/internal/wifi"
	mdwifi "github.com/mdlayher/wifi"
	"github.com/stretchr/testify/require"
)

var errInterfacesFailed = errors.New("interfaces failed")

type ifaceSpec struct {
	name string
	mac  string
}

type wifiTestCase struct {
	name          string
	specs         []ifaceSpec
	interfacesErr error
	expectedAddrs []net.HardwareAddr
	expectedNames []string
	expectedErr   error
}

func TestWiFiService_GetAddresses(t *testing.T) {
	t.Parallel()

	testCases := []wifiTestCase{
		{
			name: "success multiple interfaces",
			specs: []ifaceSpec{
				{name: "wlan0", mac: "00:11:22:33:44:55"},
				{name: "wlan1", mac: "aa:bb:cc:dd:ee:ff"},
			},
			interfacesErr: nil,
			expectedAddrs: []net.HardwareAddr{
				mustParseMAC(t, "00:11:22:33:44:55"),
				mustParseMAC(t, "aa:bb:cc:dd:ee:ff"),
			},
			expectedNames: nil,
			expectedErr:   nil,
		},
		{
			name:          "success empty interfaces",
			specs:         nil,
			interfacesErr: nil,
			expectedAddrs: []net.HardwareAddr{},
			expectedNames: nil,
			expectedErr:   nil,
		},
		{
			name:          "interfaces error",
			specs:         nil,
			interfacesErr: errInterfacesFailed,
			expectedAddrs: nil,
			expectedNames: nil,
			expectedErr:   errInterfacesFailed,
		},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			mockHandle := NewWiFiHandle(t)
			mockHandle.On("Interfaces").Return(
				buildInterfaces(t, testCase.specs),
				testCase.interfacesErr,
			)

			service := wifi.New(mockHandle)
			actualAddrs, err := service.GetAddresses()

			if testCase.expectedErr != nil {
				require.ErrorIs(t, err, testCase.expectedErr)
				require.ErrorContains(t, err, "getting interfaces")
				require.Nil(t, actualAddrs)

				return
			}

			require.NoError(t, err)
			require.Equal(t, testCase.expectedAddrs, actualAddrs)
		})
	}
}

func TestWiFiService_GetNames(t *testing.T) {
	t.Parallel()

	testCases := []wifiTestCase{
		{
			name: "success multiple interfaces",
			specs: []ifaceSpec{
				{name: "wlan0", mac: "00:11:22:33:44:55"},
				{name: "wlan1", mac: "aa:bb:cc:dd:ee:ff"},
			},
			interfacesErr: nil,
			expectedAddrs: nil,
			expectedNames: []string{"wlan0", "wlan1"},
			expectedErr:   nil,
		},
		{
			name:          "success empty interfaces",
			specs:         nil,
			interfacesErr: nil,
			expectedAddrs: nil,
			expectedNames: []string{},
			expectedErr:   nil,
		},
		{
			name:          "interfaces error",
			specs:         nil,
			interfacesErr: errInterfacesFailed,
			expectedAddrs: nil,
			expectedNames: nil,
			expectedErr:   errInterfacesFailed,
		},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			mockHandle := NewWiFiHandle(t)
			mockHandle.On("Interfaces").Return(
				buildInterfaces(t, testCase.specs),
				testCase.interfacesErr,
			)

			service := wifi.New(mockHandle)
			actualNames, err := service.GetNames()

			if testCase.expectedErr != nil {
				require.ErrorIs(t, err, testCase.expectedErr)
				require.ErrorContains(t, err, "getting interfaces")
				require.Nil(t, actualNames)

				return
			}

			require.NoError(t, err)
			require.Equal(t, testCase.expectedNames, actualNames)
		})
	}
}

func buildInterfaces(t *testing.T, specs []ifaceSpec) []*mdwifi.Interface {
	t.Helper()

	ifaces := make([]*mdwifi.Interface, 0, len(specs))

	for idx, spec := range specs {
		ifaces = append(ifaces, &mdwifi.Interface{
			Index:        idx + 1,
			Name:         spec.name,
			HardwareAddr: mustParseMAC(t, spec.mac),
			PHY:          1,
			Device:       1,
			Type:         mdwifi.InterfaceTypeStation,
			Frequency:    0,
		})
	}

	return ifaces
}

func mustParseMAC(t *testing.T, rawAddr string) net.HardwareAddr {
	t.Helper()

	parsedAddr, err := net.ParseMAC(rawAddr)
	require.NoError(t, err)

	return parsedAddr
}
