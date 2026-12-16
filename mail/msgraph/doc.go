// Package msgraph is the Microsoft Graph Driver for package mail. It sends from
// a Microsoft 365 mailbox, the From address of the message, as an application
// registered in Microsoft Entra ID (client credentials, no signed-in user).
//
// The application needs the Mail.Send application permission, or better the
// Exchange Online role "Application Mail.Send" scoped to the one mailbox:
// Mail.Send alone lets it send as anyone in the company.
//
// Graph answers 202 Accepted: the message was taken over, not delivered. It
// takes one body, so a message with both HTML and text is sent as HTML. Exchange
// shows recipients the display name of the mailbox, not the one From carries. A
// request over MaxRequestSize is refused with ErrMessageTooLarge before it is
// sent; larger files would need a draft, an upload session and Mail.ReadWrite.
package msgraph
