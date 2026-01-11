import React from 'react';
import './MessagesList.css';

function MessagesList({ messages, currentUserName }) {
  const formatTime = (timestamp) => {
    const date = new Date(timestamp);
    return date.toLocaleTimeString('en-US', { hour: '2-digit', minute: '2-digit' });
  };

  const formatFileSize = (bytes) => {
    if (!bytes) return '';
    if (bytes < 1024) return bytes + ' B';
    if (bytes < 1024 * 1024) return (bytes / 1024).toFixed(1) + ' KB';
    return (bytes / (1024 * 1024)).toFixed(1) + ' MB';
  };

  return (
    <div className="messages-container">
      {messages.map((msg) => (
        <div
          key={msg.id}
          className={`message ${msg.user_name === currentUserName ? 'own-message' : ''}`}
        >
          <div className="message-header">
            <span className="message-user">{msg.user_name}</span>
            <span className="message-time">{formatTime(msg.created_at)}</span>
          </div>
          <div className="message-text">{msg.message}</div>
          {msg.file_url && (
            <div className="message-attachment">
              <a href={msg.file_url} target="_blank" rel="noopener noreferrer" className="file-link">
                <span className="file-icon">📎</span>
                <span className="file-details">
                  <span className="file-name">{msg.file_name}</span>
                  {msg.file_size && (
                    <span className="file-size">{formatFileSize(msg.file_size)}</span>
                  )}
                </span>
              </a>
            </div>
          )}
        </div>
      ))}
    </div>
  );
}

export default MessagesList;
