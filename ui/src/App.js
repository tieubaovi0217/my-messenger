import { useState, useEffect, useCallback, useRef } from 'react';
import LoginForm from './components/LoginForm';
import Sidebar from './components/Sidebar';
import ChatArea from './components/ChatArea';
import Notification from './components/Notification';
import './App.css';

const API_URL = 'http://localhost:8080/api';
const WS_URL = 'ws://localhost:8080/ws';

function App() {
  const [userName, setUserName] = useState('');
  const [isLoggedIn, setIsLoggedIn] = useState(false);
  const [groups, setGroups] = useState([]);
  const [selectedGroup, setSelectedGroup] = useState(null);
  const [messages, setMessages] = useState([]);
  const [newMessage, setNewMessage] = useState('');
  const [newGroupName, setNewGroupName] = useState('');
  const [showCreateGroup, setShowCreateGroup] = useState(false);
  const [activeUsers, setActiveUsers] = useState([]);
  const [notification, setNotification] = useState(null);
  const wsRef = useRef(null);

  // Request browser notification permission on login
  useEffect(() => {
    if (isLoggedIn && 'Notification' in window && Notification.permission === 'default') {
      Notification.requestPermission();
    }
  }, [isLoggedIn]);

  const loadGroups = useCallback(async () => {
    try {
      const response = await fetch(`${API_URL}/groups`);
      const data = await response.json();
      setGroups(data || []);
    } catch (error) {
      console.error('Error loading groups:', error);
    }
  }, []);

  const loadMessages = useCallback(async () => {
    if (!selectedGroup) return;
    try {
      const response = await fetch(`${API_URL}/groups/${selectedGroup.id}/messages`);
      const data = await response.json();
      setMessages(data || []);
    } catch (error) {
      console.error('Error loading messages:', error);
    }
  }, [selectedGroup]);

  const loadActiveUsers = useCallback(async () => {
    if (!selectedGroup) return;
    try {
      const response = await fetch(`${API_URL}/groups/${selectedGroup.id}/users`);
      const data = await response.json();
      setActiveUsers(data || []);
    } catch (error) {
      console.error('Error loading active users:', error);
      setActiveUsers([]);
    }
  }, [selectedGroup]);

  const loadAllActiveUsers = useCallback(async () => {
    try {
      const response = await fetch(`${API_URL}/users/active`);
      const data = await response.json();
      setActiveUsers(data || []);
    } catch (error) {
      console.error('Error loading all active users:', error);
      setActiveUsers([]);
    }
  }, []);

  useEffect(() => {
    if (isLoggedIn) {
      loadGroups();
      loadAllActiveUsers();
      // Poll all active users every 3 seconds
      const interval = setInterval(loadAllActiveUsers, 3000);
      return () => clearInterval(interval);
    }
  }, [isLoggedIn, loadGroups, loadAllActiveUsers]);

  // WebSocket connection - only setup on login, teardown on logout
  useEffect(() => {
    if (!isLoggedIn) return;

    console.log('Establishing WebSocket connection...');
    
    // Single WebSocket connection for the user
    const ws = new WebSocket(`${WS_URL}?userName=${encodeURIComponent(userName)}`);
    
    ws.onopen = () => {
      console.log('WebSocket connected');
    };

    ws.onmessage = (event) => {
      try {
        const newMessage = JSON.parse(event.data);
        
        // Update messages if this is the selected group
        setSelectedGroup(currentSelectedGroup => {
          if (currentSelectedGroup && newMessage.group_id === currentSelectedGroup.id) {
            setMessages((prevMessages) => {
              const messageExists = prevMessages.some(msg => msg.id === newMessage.id);
              if (messageExists) return prevMessages;
              return [...prevMessages, newMessage];
            });
          }
          return currentSelectedGroup;
        });

        // Update groups list to reflect the message was received
        setGroups(prevGroups => {
          return prevGroups.map(g => 
            g.id === newMessage.group_id ? { ...g, lastMessage: newMessage } : g
          );
        });

        // Show notification for messages from other users
        if (newMessage.user_name !== userName) {
          // Find group name from groups list
          setGroups(currentGroups => {
            const group = currentGroups.find(g => g.id === newMessage.group_id);
            if (group) {
              setNotification({
                ...newMessage,
                group_name: group.name
              });

              // Show browser notification
              if ('Notification' in window && Notification.permission === 'granted') {
                new Notification(`New message from ${newMessage.user_name}`, {
                  body: newMessage.message,
                  icon: '/favicon.ico',
                  tag: `msg-${newMessage.id}`,
                  data: { groupId: newMessage.group_id }
                });
              }
            }
            return currentGroups;
          });
        }
      } catch (error) {
        console.error('Error parsing WebSocket message:', error);
      }
    };

    ws.onerror = (error) => {
      console.error('WebSocket error:', error);
    };

    ws.onclose = () => {
      console.log('WebSocket disconnected');
    };

    wsRef.current = ws;

    // Cleanup connection on logout
    return () => {
      console.log('Closing WebSocket connection...');
      if (ws.readyState === WebSocket.OPEN) {
        ws.close();
      }
    };
  }, [isLoggedIn, userName]);

  // Load messages when selecting a group
  useEffect(() => {
    if (selectedGroup) {
      loadMessages();
      const activeUsersInterval = setInterval(loadAllActiveUsers, 3000);
      return () => clearInterval(activeUsersInterval);
    }
  }, [selectedGroup, loadMessages, loadAllActiveUsers]);

  const handleLogin = () => {
    setIsLoggedIn(true);
  };

  const handleCreateGroup = async () => {
    if (!newGroupName.trim()) return;

    try {
      const response = await fetch(`${API_URL}/groups`, {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ name: newGroupName }),
      });

      if (response.ok) {
        const newGroup = await response.json();
        setGroups([newGroup, ...groups]);
        setNewGroupName('');
        setShowCreateGroup(false);
      } else {
        alert('Failed to create group. Name might already exist.');
      }
    } catch (error) {
      console.error('Error creating group:', error);
    }
  };

  const handleSendMessage = async () => {
    console.log('handleSendMessage called', { newMessage, selectedGroup, userName });
    if (!newMessage.trim() || !selectedGroup) {
      console.log('Message not sent: empty message or no group selected');
      return;
    }

    try {
      console.log('Sending message to API...');
      const response = await fetch(`${API_URL}/groups/${selectedGroup.id}/messages`, {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({
          user_name: userName,
          message: newMessage,
        }),
      });

      console.log('Response status:', response.status);
      if (response.ok) {
        const result = await response.json();
        console.log('Message sent successfully:', result);
        setNewMessage('');
        // No need to call loadMessages - WebSocket will handle the update
      } else {
        console.error('Failed to send message, status:', response.status);
      }
    } catch (error) {
      console.error('Error sending message:', error);
    }
  };

  const handleLogout = () => {
    setIsLoggedIn(false);
    setUserName('');
    setSelectedGroup(null);
  };

  if (!isLoggedIn) {
    return (
      <LoginForm
        userName={userName}
        setUserName={setUserName}
        onLogin={handleLogin}
      />
    );
  }

  return (
    <div className="app">
      <Sidebar
        groups={groups}
        selectedGroup={selectedGroup}
        onSelectGroup={setSelectedGroup}
        showCreateGroup={showCreateGroup}
        setShowCreateGroup={setShowCreateGroup}
        newGroupName={newGroupName}
        setNewGroupName={setNewGroupName}
        onCreateGroup={handleCreateGroup}
        userName={userName}
        onLogout={handleLogout}
        activeUsers={activeUsers}
      />
      <ChatArea
        selectedGroup={selectedGroup}
        messages={messages}
        currentUserName={userName}
        newMessage={newMessage}
        setNewMessage={setNewMessage}
        onSendMessage={handleSendMessage}
      />
      {notification && (
        <Notification
          message={notification}
          onClose={() => setNotification(null)}
        />
      )}
    </div>
  );
}

export default App;
