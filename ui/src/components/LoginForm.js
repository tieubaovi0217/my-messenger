import React from 'react';
import './LoginForm.css';

function LoginForm({ userName, setUserName, onLogin }) {
  const handleSubmit = (e) => {
    e.preventDefault();
    if (userName.trim()) {
      onLogin();
    }
  };

  return (
    <div className="login-container">
      <div className="login-box">
        <h1>Welcome to Chat App</h1>
        <form onSubmit={handleSubmit}>
          <input
            type="text"
            placeholder="Enter your name"
            value={userName}
            onChange={(e) => setUserName(e.target.value)}
            className="login-input"
          />
          <button type="submit" className="login-button">
            Join Chat
          </button>
        </form>
      </div>
    </div>
  );
}

export default LoginForm;
