package logsevents

import (
	"testing"

	"github.com/multiversx/mx-chain-core-go/data/transaction"
	"github.com/multiversx/mx-chain-es-indexer-go/data"
	"github.com/stretchr/testify/require"
)

func TestDRWAEventsProcessorMarksTransaction(t *testing.T) {
	t.Parallel()

	tx := &data.Transaction{}
	hash := "hash"
	proc := newDRWAEventsProcessor()

	res := proc.processEvent(&argsProcessEvent{
		event: &transaction.Event{Identifier: []byte("drwaDenial")},
		txs: map[string]*data.Transaction{
			hash: tx,
		},
		txHashHexEncoded: hash,
	})

	require.True(t, res.processed)
	require.True(t, tx.HasOperations)
	require.Equal(t, "drwa", tx.Operation)
	require.Equal(t, "drwaDenial", tx.Function)
}

func TestDRWAEventsProcessorBuildsTokenInfoForAssetRegistration(t *testing.T) {
	t.Parallel()

	proc := newDRWAEventsProcessor()
	res := proc.processEvent(&argsProcessEvent{
		event: &transaction.Event{
			Identifier: []byte(drwaAssetRegisteredEvent),
			Topics: [][]byte{
				[]byte("HOTEL-1234"),
				[]byte("policy-hotel-1"),
				[]byte("true"),
			},
		},
		txs:              map[string]*data.Transaction{},
		txHashHexEncoded: "hash",
	})

	require.True(t, res.processed)
	require.NotNil(t, res.tokenInfo)
	require.Equal(t, "HOTEL-1234", res.tokenInfo.Token)
	require.True(t, res.tokenInfo.Drwa.Regulated)
	require.Equal(t, "policy-hotel-1", res.tokenInfo.Drwa.PolicyID)
}

func TestDRWAEventsProcessorBuildsTokenInfoForTokenPolicy(t *testing.T) {
	t.Parallel()

	proc := newDRWAEventsProcessor()
	res := proc.processEvent(&argsProcessEvent{
		event: &transaction.Event{
			Identifier: []byte(drwaTokenPolicyEvent),
			Topics: [][]byte{
				[]byte("HOTEL-1234"),
				[]byte("true"),
				[]byte("true"),
				[]byte("false"),
				{2},
			},
		},
		txs:              map[string]*data.Transaction{},
		txHashHexEncoded: "hash",
	})

	require.True(t, res.processed)
	require.NotNil(t, res.tokenInfo)
	require.True(t, res.tokenInfo.Drwa.Regulated)
	require.True(t, res.tokenInfo.Drwa.GlobalPause)
	require.False(t, res.tokenInfo.Drwa.StrictAuditorMode)
	require.Equal(t, uint64(2), res.tokenInfo.Drwa.TokenPolicyVersion)
}
