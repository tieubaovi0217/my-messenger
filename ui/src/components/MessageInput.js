import React from 'react';
import FileUpload from './FileUpload';
import './MessageInput.css';

function MessageInput({ newMessage, setNewMessage, onSendMessage, groupId, userName }) {
  const handleSubmit = (e) => {
    e.preventDefault();
    console.log('MessageInput handleSubmit called', { newMessage, hasOnSendMessage: !!onSendMessage });
    if (newMessage.trim()) {
      console.log('Calling onSendMessage...');
      onSendMessage();
    } else {
      console.log('Message is empty, not sending');
    }
  };

  return (
    <form onSubmit={handleSubmit} className="message-form">
      <FileUpload 
        groupId={groupId}
        userName={userName}
        onUploadSuccess={(message) => {
          console.log('File uploaded:', message);
        }}
      />
      <input
        type="text"
        placeholder="Type a message..."
        value={newMessage}
        onChange={(e) => setNewMessage(e.target.value)}
        className="message-input"
      />
      <button type="submit" className="send-button">
        Send
      </button>
    </form>
  );
}

export default MessageInput;
