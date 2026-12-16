package main

import(
	"strings"
	"slices"
	"tap/protocol"
	"encoding/json"
)

func (s *Server) handleQuest(c *Client, m string) error {
	validActions:= []string{"STATUS", "ACCEPT", "SUBMIT"}
	cmd, msg, _ := strings.Cut(m, " ")
	cmd = strings.ToUpper(cmd)
	msg = strings.TrimSpace(msg)
	if !slices.Contains(validActions, cmd) {
		return protocol.ErrQuestCmd
	}
	if msg == "" {
			return protocol.ErrMissingArg
	}
	switch cmd{
	case "STATUS":
		status, err := s.game.GetQuestStatus(c.pseudo, msg)
		if err != nil {
			c.logAndClient("err", err.Error())
			return nil
		}
		data, jsonErr := json.Marshal(status) // log le JSON sur le serveur ?
		if jsonErr != nil{
			ErrLogger.Error("STATUS json marshal failed", "player", c.pseudo, "error", err)
			c.logAndClient("err", jsonErr.Error())
			return nil
		}
		c.logAndClient("ok", string(data))

	case "ACCEPT":
		newQuest, err := s.game.AcceptQuest(c.pseudo, msg)
		if err != nil {
			c.logAndClient("err", err.Error())
			return nil
		}
		data, jsonErr := json.Marshal(newQuest) // log le JSON sur le serveur ?
		if jsonErr != nil{
			ErrLogger.Error("ACCEPT json marshal failed", "player", c.pseudo, "error", jsonErr)
			c.logAndClient("err", jsonErr.Error())
			return nil
		}
		InfLogger.Info("quest accepted", "player", c.pseudo, "quest_id", newQuest.QuestID, "quest_name", newQuest.QuestName, "progress", newQuest.CurrentProgress, "requirement", newQuest.TargetRequirement)
		c.logAndClient("ok", string(data))

	case "SUBMIT":
		submitQuest, err := s.game.SubmitQuest(c.pseudo, msg)
		if err != nil {
			c.logAndClient("err", err.Error())
			return nil
		}
		data, jsonErr := json.Marshal(submitQuest) // log le JSON sur le serveur ?
		if jsonErr != nil{
			ErrLogger.Error("SUBMIT json marshal failed", "player", c.pseudo, "error", jsonErr)
			c.logAndClient("err", jsonErr.Error())
			return nil
		}
		InfLogger.Info("quest completed", "player", c.pseudo, "quest_id", submitQuest.QuestID, "quest_name", submitQuest.QuestName, "reward_items", submitQuest.RewardItems, "reward_currency", submitQuest.RewardCurrency)
		c.logAndClient("ok", string(data))

	}
	return nil
}