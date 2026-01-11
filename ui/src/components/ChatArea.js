import React from 'react';
import MessagesList from './MessagesList';
import MessageInput from './MessageInput';
import './ChatArea.css';

function ChatArea({
  selectedGroup,
  messages,
  currentUserName,
  newMessage,
  setNewMessage,
  onSendMessage
}) {
  if (!selectedGroup) {
    return (
      <div className="chat-area">
        <div className="no-chat-selected">
          <h2>Select a chat group to start messaging</h2>
        </div>
      </div>
    );
  }

  return (
    <div className="chat-area">
      <div className="chat-header">
        <h2>{selectedGroup.name}</h2>
      </div>

      <MessagesList messages={messages} currentUserName={currentUserName} />

      <MessageInput
        newMessage={newMessage}
        setNewMessage={setNewMessage}
        onSendMessage={onSendMessage}
        groupId={selectedGroup.id}
        userName={currentUserName}
      />
    </div>
  );
}

export default ChatArea;
