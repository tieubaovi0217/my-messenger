import React, { useEffect } from 'react';
import './Notification.css';

function Notification({ message, onClose }) {
  useEffect(() => {
    const timer = setTimeout(() => {
      onClose();
    }, 5000); // Auto-close after 5 seconds

    return () => clearTimeout(timer);
  }, [onClose]);

  if (!message) return null;

  return (
    <div className="notification-popup">
      <div className="notification-content">
        <div className="notification-header">
          <span className="notification-icon">💬</span>
          <strong>{message.user_name}</strong>
          <button className="notification-close" onClick={onClose}>×</button>
        </div>
        <div className="notification-body">
          {message.message}
        </div>
        <div className="notification-group">
          in {message.group_name}
        </div>
      </div>
    </div>
  );
}

export default Notification;
