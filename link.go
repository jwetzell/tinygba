package tinygba

import (
	"device/gba"
)

type LinkCable struct {
	receivedData [4]uint16
}

func (l *LinkCable) SetMultiPlayMode(baudRate uint8) {
	gba.SIO.RCNT.ClearBits(1 << gba.SIO_RCNT_MODE_Pos)
	gba.SIOMULTI.CNT.Set(1 << gba.SIOCNT_NORMAL_MODE_Pos)
	gba.SIOMULTI.CNT.SetBits(uint16(baudRate))
	gba.SIOMULTI.MLT_SEND.Set(0)
}

func (l *LinkCable) IsMaster() bool {
	return !gba.SIOMULTI.CNT.HasBits(1 << gba.SIOCNT_MULTI_SI_Pos)
}

func (l *LinkCable) IsReady() bool {
	return gba.SIOMULTI.CNT.HasBits(1 << gba.SIOCNT_MULTI_STARTBUSY_Pos)
}

func (l *LinkCable) HasError() bool {
	return gba.SIOMULTI.CNT.HasBits(1 << gba.SIOCNT_MULTI_ERR_Pos)
}

func (l *LinkCable) GetPlayerData(id uint8) uint16 {
	if id < 4 {
		return l.receivedData[id]
	}
	return 0
}

func (l *LinkCable) Transfer(data uint16) [4]uint16 {
	gba.SIOMULTI.MLT_SEND.Set(data)
	gba.SIOMULTI.CNT.SetBits(1 << gba.SIOCNT_MULTI_STARTBUSY_Pos)
	//TODO: use interrupts instead of busy waiting
	for !gba.SIOMULTI.CNT.HasBits(1 << gba.SIOCNT_MULTI_STARTBUSY_Pos) {

	}

	l.receivedData[0] = gba.SIOMULTI.MULTI0.Get()
	l.receivedData[1] = gba.SIOMULTI.MULTI1.Get()
	l.receivedData[2] = gba.SIOMULTI.MULTI2.Get()
	l.receivedData[3] = gba.SIOMULTI.MULTI3.Get()
	return l.receivedData
}
