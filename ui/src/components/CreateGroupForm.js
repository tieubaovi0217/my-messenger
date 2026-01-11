import React from 'react';
import './CreateGroupForm.css';

function CreateGroupForm({ newGroupName, setNewGroupName, onSubmit }) {
  const handleSubmit = (e) => {
    e.preventDefault();
    if (newGroupName.trim()) {
      onSubmit();
    }
  };

  return (
    <form onSubmit={handleSubmit} className="create-group-form">
      <input
        type="text"
        placeholder="Group name"
        value={newGroupName}
        onChange={(e) => setNewGroupName(e.target.value)}
        className="group-input"
      />
      <button type="submit" className="submit-group-btn">
        Create
      </button>
    </form>
  );
}

export default CreateGroupForm;
