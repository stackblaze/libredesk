package conversation

import (
	"github.com/abhinavxd/libredesk/internal/envelope"
	"github.com/lib/pq"
)

// PermanentlyDeleteConversation deletes a ticket and remembers its email
// Message-IDs so the mailbox poll does not import the same messages again.
func (m *Manager) PermanentlyDeleteConversation(uuid string) error {
	if _, err := m.q.SuppressMessageSourceIDs.Exec(uuid); err != nil {
		m.lo.Error("error recording deleted message ids", "uuid", uuid, "error", err)
		return envelope.NewError(envelope.GeneralError, m.i18n.T("globals.messages.somethingWentWrong"), nil)
	}
	return m.DeleteConversation(uuid)
}

// sourceIDSuppressed reports whether a Message-ID belonged to a ticket that was permanently deleted.
func (m *Manager) sourceIDSuppressed(messageIDs []string) (bool, error) {
	if len(messageIDs) == 0 {
		return false, nil
	}
	var suppressed bool
	if err := m.q.MessageSourceIDSuppressed.Get(&suppressed, pq.Array(messageIDs)); err != nil {
		m.lo.Error("error checking suppressed message ids", "error", err)
		return false, err
	}
	return suppressed, nil
}
