package questlog

import "testing"

func journal() []Row {
	return []Row{
		{Seq: 1, Kind: KindJourneyStarted},
		{Seq: 2, Kind: KindCheckpoint, Step: "phone_entered"},
		{Seq: 3, Kind: KindStepStarted, Step: "send_otp", Attempt: 1},
		{Seq: 4, Kind: KindStepFailed, Step: "send_otp", Attempt: 1, Ref: 3},
		{Seq: 5, Kind: KindStepStarted, Step: "send_otp", Attempt: 2},
		{Seq: 6, Kind: KindStepCompleted, Step: "send_otp", Attempt: 2, Ref: 5},
		{Seq: 7, Kind: KindStepStarted, Step: "otp_verify", Attempt: 1},
		{Seq: 8, Kind: KindStepFailed, Step: "otp_verify", Attempt: 1, Ref: 7},
		{Seq: 9, Kind: KindStepStarted, Step: "otp_verify", Attempt: 2},
		{Seq: 10, Kind: KindStepFailed, Step: "otp_verify", Attempt: 2, Ref: 9},
		{Seq: 11, Kind: KindStepStarted, Step: "otp_verify", Attempt: 3},
		{Seq: 12, Kind: KindStepFailed, Step: "otp_verify", Attempt: 3, Ref: 11},
		{Seq: 13, Kind: KindRespawn, Ref: 2},
		{Seq: 14, Kind: KindStepStarted, Step: "send_otp", Attempt: 1},
		{Seq: 15, Kind: KindStepCompleted, Step: "send_otp", Attempt: 1, Ref: 14},
		{Seq: 16, Kind: KindStepStarted, Step: "otp_verify", Attempt: 1},
		{Seq: 17, Kind: KindStepCompleted, Step: "otp_verify", Attempt: 1, Ref: 16},
		{Seq: 18, Kind: KindJourneyEnded},
	}
}

func TestSeqOrder(t *testing.T) {
	events := journal()
	for i, event := range events {
		if event.Seq != int64(i+1) {
			t.Errorf("Sequence error : want %d got %d", int64(i+1), event.Seq)
		}
	}
}

func TestRef(t *testing.T) {
	events := journal()

	for _, event := range events {
		targetEvent := event.Ref - 1
		switch event.Kind {
		case KindStepFailed, KindStepCompleted:
			if event.Ref <= 0 || event.Ref >= event.Seq { // Row shouldn't point to a later row or itself or larger row than the last Sequence number
				t.Errorf("Reference not found for %s kind of sequence %d", event.Kind, event.Seq)
				continue
			}
			if events[targetEvent].Kind != KindStepStarted {
				t.Errorf("Reference step of Seq %d which is %s is not of kind %s", events[targetEvent].Seq, events[targetEvent].Kind, KindStepStarted)
			}
			if events[targetEvent].Step != event.Step || events[targetEvent].Attempt != event.Attempt {
				t.Errorf("Reference number %d for the event is pointed to wrong start/counter sequence", event.Ref)
			}
		case KindRespawn:
			if event.Ref <= 0 || event.Ref >= event.Seq {
				t.Errorf("Reference not found for %s kind of sequence %d", event.Kind, event.Seq)
				continue
			}
			if events[targetEvent].Kind != KindCheckpoint {
				t.Errorf("Reference step of Seq %d which is %s is not of kind %s", events[targetEvent].Seq, events[targetEvent].Kind, KindCheckpoint)
			}
		default:
			if event.Ref != 0 {
				t.Errorf("For the sequence %d of kind %s shouldn't have a reference", event.Seq, event.Kind)
			}
		}
	}
}
