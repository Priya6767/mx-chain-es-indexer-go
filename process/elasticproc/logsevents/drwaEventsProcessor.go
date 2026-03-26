package logsevents

import (
	"math/big"
	"strings"

	"github.com/multiversx/mx-chain-es-indexer-go/data"
)

const (
	drwaAssetRegisteredEvent = "drwaAssetRegistered"
	drwaTokenPolicyEvent     = "drwaTokenPolicy"
)

type drwaEventsProcessor struct{}

func newDRWAEventsProcessor() *drwaEventsProcessor {
	return &drwaEventsProcessor{}
}

func (dep *drwaEventsProcessor) processEvent(args *argsProcessEvent) argOutputProcessEvent {
	identifier := string(args.event.GetIdentifier())
	if !strings.HasPrefix(strings.ToLower(identifier), "drwa") {
		return argOutputProcessEvent{}
	}

	tokenInfo := dep.tryBuildTokenInfo(identifier, args)

	tx, ok := args.txs[args.txHashHexEncoded]
	if ok {
		tx.HasOperations = true
		tx.Operation = "drwa"
		tx.Function = identifier
		return argOutputProcessEvent{processed: true, tokenInfo: tokenInfo}
	}

	scr, ok := args.scrs[args.txHashHexEncoded]
	if ok {
		scr.HasOperations = true
		scr.Operation = "drwa"
		scr.Function = identifier
		return argOutputProcessEvent{processed: true, tokenInfo: tokenInfo}
	}

	return argOutputProcessEvent{processed: true, tokenInfo: tokenInfo}
}

func (dep *drwaEventsProcessor) tryBuildTokenInfo(identifier string, args *argsProcessEvent) *data.TokenInfo {
	topics := args.event.GetTopics()
	switch identifier {
	case drwaAssetRegisteredEvent:
		if len(topics) < 3 {
			return nil
		}

		return &data.TokenInfo{
			Token: string(topics[0]),
			Drwa: &data.DrwaTokenInfo{
				Regulated: bytesToBool(topics[2]),
				PolicyID:  string(topics[1]),
			},
			DrwaUpdate: true,
		}
	case drwaTokenPolicyEvent:
		if len(topics) < 5 {
			return nil
		}

		return &data.TokenInfo{
			Token: string(topics[0]),
			Drwa: &data.DrwaTokenInfo{
				Regulated:          bytesToBool(topics[1]),
				GlobalPause:        bytesToBool(topics[2]),
				StrictAuditorMode:  bytesToBool(topics[3]),
				TokenPolicyVersion: big.NewInt(0).SetBytes(topics[4]).Uint64(),
			},
			DrwaUpdate: true,
		}
	default:
		return nil
	}
}
