import React from 'react';
import './GroupsList.css';

function GroupsList({ groups, selectedGroup, onSelectGroup }) {
  return (
    <div className="groups-list">
      {groups.map((group) => (
        <div
          key={group.id}
          className={`group-item ${selectedGroup?.id === group.id ? 'active' : ''}`}
          onClick={() => onSelectGroup(group)}
        >
          <div className="group-name">{group.name}</div>
        </div>
      ))}
    </div>
  );
}

export default GroupsList;
