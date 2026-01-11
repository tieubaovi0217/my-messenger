import React from 'react';
import CreateGroupForm from './CreateGroupForm';
import GroupsList from './GroupsList';
import './Sidebar.css';

function Sidebar({
  groups,
  selectedGroup,
  onSelectGroup,
  showCreateGroup,
  setShowCreateGroup,
  newGroupName,
  setNewGroupName,
  onCreateGroup,
  userName,
  onLogout,
  activeUsers
}) {
  return (
    <div className="sidebar">
      <div className="sidebar-header">
        <h2>Chat Groups</h2>
        <button
          className="create-group-btn"
          onClick={() => setShowCreateGroup(!showCreateGroup)}
        >
          +
        </button>
      </div>

      {showCreateGroup && (
        <CreateGroupForm
          newGroupName={newGroupName}
          setNewGroupName={setNewGroupName}
          onSubmit={onCreateGroup}
        />
      )}

      <GroupsList
        groups={groups}
        selectedGroup={selectedGroup}
        onSelectGroup={onSelectGroup}
      />

      {activeUsers.length > 0 && (
        <div className="active-users">
          <h3>Active Users ({activeUsers.length})</h3>
          <ul className="active-users-list">
            {activeUsers.map((user, index) => (
              <li key={index} className="active-user-item">
                <span className="status-indicator"></span>
                {user}
              </li>
            ))}
          </ul>
        </div>
      )}

      <div className="user-info">
        <div className="user-name">👤 {userName}</div>
        <button className="logout-btn" onClick={onLogout}>
          Logout
        </button>
      </div>
    </div>
  );
}

export default Sidebar;
