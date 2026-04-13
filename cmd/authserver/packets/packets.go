package packets

import (
	"encoding/binary"
	"fmt"
	"strings"

	utilbytes "github.com/davidaaronburns/voidcore/internal/bytes"
)

type PacketEncoder interface {
	Encode() []byte
}

const CmdAuthLogonChallengeClientMinSize int = (1 + 1 + 2 + 4 + 3 + 2 + 4 + 4 + 4 + 4 + 4 + 1)

type CmdAuthLogonChallengeClient struct {
	Opcode            uint8
	ProtocolVersion   uint8
	Size              uint16
	GameName          string
	VersionMajor      uint8
	VersionMinor      uint8
	VersionPatch      uint8
	Build             uint16
	Platform          string
	OS                string
	Locale            string
	WorldRegionBias   uint32
	IP                uint32
	AccountNameLength uint8
	AccountName       string
}

func DecodeCmdAuthLogonChallengeClient(bytes []byte) (*CmdAuthLogonChallengeClient, error) {
	if len(bytes) < CmdAuthLogonChallengeClientMinSize {
		return nil, fmt.Errorf("failed to parse CMD_AUTH_LOGON_CHALLENGE_CLIENT bytes are wrong size")
	}

	res := &CmdAuthLogonChallengeClient{}
	res.Opcode = bytes[0]
	res.ProtocolVersion = bytes[1]
	res.Size = binary.LittleEndian.Uint16(bytes[2:4])
	res.GameName = string(bytes[4:8])
	res.VersionMajor = bytes[8]
	res.VersionMinor = bytes[9]
	res.VersionPatch = bytes[10]
	res.Build = binary.LittleEndian.Uint16(bytes[11:13])
	res.Platform = string(utilbytes.Reverse(bytes[13:17]))
	res.OS = strings.ReplaceAll(string(utilbytes.Reverse(bytes[17:21])), "\x00", "")
	res.Locale = string(utilbytes.Reverse(bytes[21:25]))
	res.WorldRegionBias = binary.LittleEndian.Uint32(bytes[25:29])
	res.IP = binary.BigEndian.Uint32(bytes[29:33])
	res.AccountNameLength = bytes[33]
	res.AccountName = string(bytes[34 : 34+res.AccountNameLength])

	return res, nil
}

type CmdAuthLogonChallengeServer struct {
	Opcode            uint8
	ProtocolVersion   uint8
	Result            uint8
	ServerPublicKey   []uint8
	GeneratorLength   uint8
	Generator         uint8
	LargeSafePrimeLen uint8
	LargeSafePrime    []uint8
	Salt              []uint8
	CrcSalt           []uint8
	SecurityFlags     uint8
}

func (c *CmdAuthLogonChallengeServer) Encode() []byte {
	var bytes []byte
	bytes = append(bytes, c.Opcode)
	bytes = append(bytes, c.ProtocolVersion)
	bytes = append(bytes, c.Result)

	if c.Result == uint8(WowSuccess) {
		bytes = append(bytes, c.ServerPublicKey[:]...)
		bytes = append(bytes, c.GeneratorLength)
		bytes = append(bytes, c.Generator)
		bytes = append(bytes, c.LargeSafePrimeLen)
		bytes = append(bytes, c.LargeSafePrime...)
		bytes = append(bytes, c.Salt[:]...)
		bytes = append(bytes, c.CrcSalt[:]...)
		bytes = append(bytes, c.SecurityFlags)

		// PIN Input
		if c.SecurityFlags&0x01 != 0 {
			bytes = append(bytes, make([]byte, 20)...)
		}

		// Matrix Input
		if c.SecurityFlags&0x02 != 0 {
			bytes = append(bytes, make([]byte, 12)...)
		}

		// Security Token Input
		if c.SecurityFlags&0x04 != 0 {
			bytes = append(bytes, 0x01)
		}
	}

	return bytes
}

const CmdAuthLogonProofClientSize int = 0

type CmdAuthLogonProofClient struct {
	Opcode          uint8
	ClientPublicKey []uint8
	ClientProof     []uint8
	CrcHash         []uint8
	NumKeys         uint8
	SecurityFlags   uint8
}

func DecodeCmdAuthLogonProofClient(bytes []byte) (*CmdAuthLogonProofClient, error) {
	if len(bytes) < CmdAuthLogonProofClientSize {
		return nil, fmt.Errorf("failed to parse CMD_AUTH_LOGON_PROOF_CLIENT bytes are wrong size: got %v expected %v", len(bytes), CmdAuthLogonProofClientSize)
	}

	res := &CmdAuthLogonProofClient{}
	res.Opcode = bytes[0]
	res.ClientPublicKey = bytes[1:33]
	res.ClientProof = bytes[33:53]
	res.CrcHash = bytes[53:73]
	res.NumKeys = bytes[73]
	res.SecurityFlags = bytes[74]

	return res, nil
}

type CmdAuthLogonProofServer struct {
	Opcode           uint8
	Result           uint8
	ServerProof      []uint8
	AccountFlag      uint32
	HardwareSurveyId uint32
	LoginFlags       uint16
}

func (c *CmdAuthLogonProofServer) Encode() []byte {
	var bytes []byte
	bytes = append(bytes, c.Opcode)
	bytes = append(bytes, c.Result)

	if c.Result == uint8(WowSuccess) {
		bytes = append(bytes, c.ServerProof...)
		bytes = binary.LittleEndian.AppendUint32(bytes, c.AccountFlag)
		bytes = binary.LittleEndian.AppendUint32(bytes, c.HardwareSurveyId)
		bytes = binary.LittleEndian.AppendUint16(bytes, c.LoginFlags)
	} else {
		bytes = append(bytes, []byte{0x00, 0x00}...)
	}

	return bytes
}

type CmdAuthReconnectChallengeClient struct {
	Opcode            uint8
	ProtocolVersion   uint8
	Size              uint16
	GameName          [4]uint8
	Version           [3]uint8
	Build             uint16
	Platform          [4]uint8
	OS                [4]uint8
	Locale            [4]uint8
	WorldRegionBias   uint32
	IP                uint32
	AccountNameLength uint8
	AccountName       []uint8
}

func DecodeCmdAuthReconnectChallengeClient(bytes []byte) *CmdAuthReconnectChallengeClient {
	return nil
}

type CmdAuthReconnectChallengeServer struct {
	Opcode        uint8
	Result        uint8
	ChallengeData [16]uint8
	ChecksumSalt  [16]uint8
}

func (c *CmdAuthReconnectChallengeServer) Encode() []byte {
	return nil
}

type CmdAuthReconnectProofClient struct {
	Opcode         uint8
	ProofData      [16]uint8
	ClientProof    [20]uint8
	ClientChecksum [20]uint8
	KeyCount       uint8
}

func DecodeCmdAuthReconnectProofClient(bytes []byte) *CmdAuthReconnectProofClient {
	return nil
}

type CmdAuthReconnectProofServer struct {
	Opcode   uint8
	Error    uint8
	Unknown0 uint16
}

func (c *CmdAuthReconnectProofServer) Encode() []byte {
	return nil
}

type CmdSurveyResultClient struct {
	Opcode               uint8
	SurveyId             uint32
	Error                uint8
	CompressedDataLength uint16
	CompressedData       []uint8
}

func DecodeCmdSurveyResultClient(bytes []byte) *CmdSurveyResultClient {
	return nil
}

type CmdRealmListClient struct {
	Opcode  uint8
	Padding uint32
}

func DecodeCmdRealmListClient(bytes []byte) *CmdRealmListClient {
	return nil
}

type CmdRealmListServer struct {
	RealmType     uint8
	Locked        uint8
	RealmFlags    uint8
	RealmName     []uint8
	Address       []uint8
	Population    float32
	NumChars      uint8
	RealmCategory uint8
	RealmId       uint8
	MajorVersion  uint8
	MinorVersion  uint8
	PatchVersion  uint8
	Revision      uint16
}

func (c *CmdRealmListServer) Encode() []byte {
	return nil
}
