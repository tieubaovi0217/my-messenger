import React, { useState } from 'react';
import './FileUpload.css';

function FileUpload({ groupId, userName, onUploadSuccess }) {
  const [selectedFile, setSelectedFile] = useState(null);
  const [uploading, setUploading] = useState(false);
  const [error, setError] = useState('');

  const handleFileSelect = (e) => {
    const file = e.target.files[0];
    setError('');

    if (!file) {
      setSelectedFile(null);
      return;
    }

    // Check file size (10MB max)
    const maxSize = 10 * 1024 * 1024;
    if (file.size > maxSize) {
      setError('File size must be less than 10MB');
      setSelectedFile(null);
      return;
    }

    setSelectedFile(file);
  };

  const handleUpload = async () => {
    if (!selectedFile) return;

    setUploading(true);
    setError('');

    try {
      const formData = new FormData();
      formData.append('file', selectedFile);
      formData.append('user_name', userName);

      const response = await fetch(
        `http://localhost:8080/api/groups/${groupId}/upload`,
        {
          method: 'POST',
          body: formData,
        }
      );

      if (!response.ok) {
        throw new Error('Upload failed');
      }

      const result = await response.json();
      setSelectedFile(null);
      if (onUploadSuccess) {
        onUploadSuccess(result);
      }

      // Reset file input
      document.getElementById('file-input').value = '';
    } catch (err) {
      console.error('Upload error:', err);
      setError('Failed to upload file');
    } finally {
      setUploading(false);
    }
  };

  const formatFileSize = (bytes) => {
    if (bytes < 1024) return bytes + ' B';
    if (bytes < 1024 * 1024) return (bytes / 1024).toFixed(1) + ' KB';
    return (bytes / (1024 * 1024)).toFixed(1) + ' MB';
  };

  return (
    <div className="file-upload">
      <input
        id="file-input"
        type="file"
        onChange={handleFileSelect}
        disabled={uploading}
        style={{ display: 'none' }}
      />
      
      <label htmlFor="file-input" className="file-select-button">
        📎
      </label>

      {selectedFile && (
        <div className="file-preview">
          <div className="file-info">
            <span className="file-name">{selectedFile.name}</span>
            <span className="file-size">{formatFileSize(selectedFile.size)}</span>
          </div>
          <button
            onClick={handleUpload}
            disabled={uploading}
            className="upload-button"
          >
            {uploading ? 'Uploading...' : 'Send'}
          </button>
          <button
            onClick={() => {
              setSelectedFile(null);
              document.getElementById('file-input').value = '';
            }}
            disabled={uploading}
            className="cancel-button"
          >
            ✕
          </button>
        </div>
      )}

      {error && <div className="upload-error">{error}</div>}
    </div>
  );
}

export default FileUpload;
