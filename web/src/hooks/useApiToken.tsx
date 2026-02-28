import { useState, useEffect } from 'react';
import { Modal, Input, message } from 'antd';

interface UseApiTokenReturn {
  token: string | null;
  isModalVisible: boolean;
  modal: React.ReactNode;
  showTokenModal: () => void;
}

export const useApiToken = (): UseApiTokenReturn => {
  const [token, setToken] = useState<string | null>(null);
  const [isModalVisible, setIsModalVisible] = useState(false);
  const [inputValue, setInputValue] = useState('');

  useEffect(() => {
    const savedToken = localStorage.getItem('cloudlink_token');
    if (savedToken) {
      setToken(savedToken);
    } else {
      setIsModalVisible(true);
    }
  }, []);

  const handleSaveToken = () => {
    if (!inputValue.trim()) {
      message.error('请输入 API Token');
      return;
    }
    localStorage.setItem('cloudlink_token', inputValue);
    setToken(inputValue);
    setInputValue('');
    setIsModalVisible(false);
    message.success('API Token 已保存');
  };

  const showTokenModal = () => {
    setInputValue('');
    setIsModalVisible(true);
  };

  const modal = (
    <Modal
      title="输入 API Token"
      open={isModalVisible}
      onOk={handleSaveToken}
      onCancel={() => {
        if (!token) {
          message.warning('需要输入 API Token 才能继续');
        } else {
          setIsModalVisible(false);
        }
      }}
      closable={!!token}
      maskClosable={false}
    >
      <Input
        placeholder="请输入 API Token"
        type="password"
        value={inputValue}
        onChange={(e) => setInputValue(e.target.value)}
        onPressEnter={handleSaveToken}
      />
    </Modal>
  );

  return {
    token,
    isModalVisible,
    modal,
    showTokenModal,
  };
};
