import { useState, useEffect, useCallback, useRef } from 'react';
import {
  Table, Button, Modal, Form, Input, Select, Tag, Space, Card,
  message, Popconfirm, Tabs, Spin, Typography, Alert, Tooltip,
} from 'antd';
import {
  PlusOutlined, ReloadOutlined, DeleteOutlined, EditOutlined,
  ApiOutlined, CheckCircleOutlined, QrcodeOutlined, KeyOutlined,
  UserOutlined, LockOutlined, CopyOutlined,
} from '@ant-design/icons';
import type { ColumnsType } from 'antd/es/table';
import dayjs from 'dayjs';
import {
  listProviders, listAccounts, createAccount, updateAccount,
  deleteAccount, testConnection, startQRLogin, connectQRStatus,
  type Account, type ProviderMeta, type AuthMethod, type FieldDef,
} from '../api/accounts';

const { TextArea } = Input;
const { Text } = Typography;

// ---- 状态标签 ----
const STATUS_MAP: Record<string, { color: string; label: string }> = {
  active:  { color: 'green',  label: '活跃' },
  pending: { color: 'gold',   label: '待验证' },
  expired: { color: 'red',    label: '失效' },
};

function StatusTag({ status }: { status: string }) {
  const cfg = STATUS_MAP[status] ?? { color: 'default', label: status };
  return <Tag color={cfg.color}>{cfg.label}</Tag>;
}

// ---- 认证方式图标 ----
const AUTH_ICON: Record<string, React.ReactNode> = {
  qrcode:   <QrcodeOutlined />,
  password: <LockOutlined />,
  cookie:   <CopyOutlined />,
  apikey:   <KeyOutlined />,
};

// ---- QR 码扫码模块 ----
function QRCodeAuth({
  providerType,
  onSuccess,
}: {
  providerType: string;
  onSuccess: (credentials: Record<string, string>) => void;
}) {
  const [qrImage, setQrImage] = useState<string>('');
  const [statusText, setStatusText] = useState('正在获取二维码...');
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState<string>('');
  const esRef = useRef<EventSource | null>(null);

  const cleanup = useCallback(() => {
    if (esRef.current) {
      esRef.current.close();
      esRef.current = null;
    }
  }, []);

  const startScan = useCallback(async () => {
    cleanup();
    setLoading(true);
    setError('');
    setQrImage('');
    setStatusText('正在获取二维码...');

    try {
      const sessionId = await startQRLogin(providerType);
      const es = connectQRStatus(
        sessionId,
        (event, data) => {
          switch (event) {
            case 'qr_ready':
              setQrImage(data.qr_image ?? '');
              setStatusText('请使用手机扫描二维码');
              setLoading(false);
              break;
            case 'scanning':
              setStatusText('已扫码，等待确认...');
              break;
            case 'confirmed':
              setStatusText('已确认，正在登录...');
              break;
            case 'success':
              setStatusText('登录成功！');
              cleanup();
              onSuccess(data as unknown as Record<string, string>);
              break;
            case 'expired':
              setStatusText('二维码已过期');
              setError('二维码已过期，请重新获取');
              cleanup();
              break;
            case 'error':
              setStatusText('扫码失败');
              setError(data.message ?? '未知错误');
              cleanup();
              break;
          }
        },
        () => {
          setError('SSE 连接断开');
          setLoading(false);
          cleanup();
        },
      );
      esRef.current = es;
    } catch (err) {
      setError(err instanceof Error ? err.message : '获取二维码失败');
      setLoading(false);
    }
  }, [providerType, onSuccess, cleanup]);

  useEffect(() => {
    startScan();
    return cleanup;
  }, [startScan, cleanup]);

  return (
    <div style={{ textAlign: 'center', padding: '16px 0' }}>
      {loading && <Spin tip="加载中..." />}
      {qrImage && (
        <div>
          <img
            src={qrImage}
            alt="扫码登录二维码"
            style={{ width: 200, height: 200, border: '1px solid #f0f0f0', borderRadius: 8 }}
          />
        </div>
      )}
      <div style={{ marginTop: 12 }}>
        <Text type={error ? 'danger' : 'secondary'}>{error || statusText}</Text>
      </div>
      {(error || !loading) && !qrImage && (
        <Button onClick={startScan} style={{ marginTop: 12 }} icon={<ReloadOutlined />}>
          重新获取二维码
        </Button>
      )}
    </div>
  );
}

// ---- 动态字段表单 ----
function DynamicFieldsForm({ fields }: { fields: FieldDef[] }) {
  return (
    <>
      {fields.map((field) => (
        <Form.Item
          key={field.name}
          name={['credentials', field.name]}
          label={field.label}
          rules={[{ required: field.required, message: `请输入${field.label}` }]}
          extra={field.help_text || undefined}
        >
          {field.type === 'textarea' ? (
            <TextArea rows={4} placeholder={field.placeholder} />
          ) : field.type === 'password' ? (
            <Input.Password placeholder={field.placeholder} />
          ) : (
            <Input placeholder={field.placeholder} />
          )}
        </Form.Item>
      ))}
    </>
  );
}

// ---- 主页面 ----
export const AccountPage: React.FC = () => {
  const [accounts, setAccounts] = useState<Account[]>([]);
  const [providers, setProviders] = useState<ProviderMeta[]>([]);
  const [loading, setLoading] = useState(false);
  const [modalOpen, setModalOpen] = useState(false);
  const [editingAccount, setEditingAccount] = useState<Account | null>(null);
  const [selectedProvider, setSelectedProvider] = useState<ProviderMeta | null>(null);
  const [testingId, setTestingId] = useState<number | null>(null);
  const [submitting, setSubmitting] = useState(false);
  const [form] = Form.useForm();

  // 加载数据
  const fetchAccounts = useCallback(async () => {
    setLoading(true);
    try {
      const data = await listAccounts();
      setAccounts(data);
    } catch (err) {
      message.error(err instanceof Error ? err.message : '加载帐号列表失败');
    } finally {
      setLoading(false);
    }
  }, []);

  const fetchProviders = useCallback(async () => {
    try {
      const data = await listProviders();
      setProviders(data);
    } catch {
      message.error('加载 Provider 列表失败');
    }
  }, []);

  useEffect(() => {
    fetchAccounts();
    fetchProviders();
  }, [fetchAccounts, fetchProviders]);

  // Provider 名称映射
  const providerDisplayName = useCallback(
    (type: string) => providers.find((p) => p.name === type)?.display_name ?? type,
    [providers],
  );

  // 打开添加弹窗
  const openAddModal = () => {
    setEditingAccount(null);
    setSelectedProvider(null);
    form.resetFields();
    setModalOpen(true);
  };

  // 打开编辑弹窗
  const openEditModal = (account: Account) => {
    setEditingAccount(account);
    const provider = providers.find((p) => p.name === account.provider_type) ?? null;
    setSelectedProvider(provider);
    form.setFieldsValue({ name: account.name, provider_type: account.provider_type });
    setModalOpen(true);
  };

  // 关闭弹窗
  const closeModal = () => {
    setModalOpen(false);
    setEditingAccount(null);
    setSelectedProvider(null);
    form.resetFields();
  };

  // Provider 选择变更
  const handleProviderChange = (providerName: string) => {
    const provider = providers.find((p) => p.name === providerName) ?? null;
    setSelectedProvider(provider);
    form.setFieldsValue({ credentials: undefined });
  };

  // QR 扫码成功回调
  const handleQRSuccess = async (credentials: Record<string, string>) => {
    const name = form.getFieldValue('name');
    const providerType = form.getFieldValue('provider_type');
    if (!name) {
      message.warning('请先填写帐号名称');
      return;
    }
    setSubmitting(true);
    try {
      await createAccount({ provider_type: providerType, name, credentials });
      message.success('帐号添加成功');
      closeModal();
      fetchAccounts();
    } catch (err) {
      message.error(err instanceof Error ? err.message : '添加帐号失败');
    } finally {
      setSubmitting(false);
    }
  };

  // 表单提交（非 QR 方式）
  const handleSubmit = async () => {
    try {
      const values = await form.validateFields();
      setSubmitting(true);

      if (editingAccount) {
        await updateAccount(editingAccount.id, {
          name: values.name,
          credentials: values.credentials,
        });
        message.success('帐号更新成功');
      } else {
        await createAccount({
          provider_type: values.provider_type,
          name: values.name,
          credentials: values.credentials,
        });
        message.success('帐号添加成功');
      }
      closeModal();
      fetchAccounts();
    } catch (err) {
      if (err instanceof Error) message.error(err.message);
    } finally {
      setSubmitting(false);
    }
  };

  // 删除帐号
  const handleDelete = async (id: number) => {
    try {
      await deleteAccount(id);
      message.success('帐号已删除');
      fetchAccounts();
    } catch (err) {
      message.error(err instanceof Error ? err.message : '删除失败');
    }
  };

  // 测试连接
  const handleTestConnection = async (id: number) => {
    setTestingId(id);
    try {
      const msg = await testConnection(id);
      message.success(msg);
    } catch (err) {
      message.error(err instanceof Error ? err.message : '连接测试失败');
    } finally {
      setTestingId(null);
    }
  };

  // 渲染认证方式 Tabs
  const renderAuthTabs = (authMethods: AuthMethod[]) => {
    if (!authMethods?.length) return <Alert message="该 Provider 未定义认证方式" type="warning" />;

    const items = authMethods.map((method) => ({
      key: method.type,
      label: (
        <span>
          {AUTH_ICON[method.type]} {method.label}
        </span>
      ),
      children: (
        <div>
          {method.description && (
            <Text type="secondary" style={{ display: 'block', marginBottom: 12 }}>
              {method.description}
            </Text>
          )}
          {method.type === 'qrcode' ? (
            <QRCodeAuth
              providerType={form.getFieldValue('provider_type')}
              onSuccess={handleQRSuccess}
            />
          ) : (
            <DynamicFieldsForm fields={method.fields} />
          )}
        </div>
      ),
    }));

    return <Tabs items={items} />;
  };

  // 表格列定义
  const columns: ColumnsType<Account> = [
    {
      title: '名称',
      dataIndex: 'name',
      key: 'name',
      ellipsis: true,
    },
    {
      title: '网盘类型',
      dataIndex: 'provider_type',
      key: 'provider_type',
      render: (type: string) => providerDisplayName(type),
    },
    {
      title: '状态',
      dataIndex: 'status',
      key: 'status',
      width: 100,
      render: (status: string) => <StatusTag status={status} />,
    },
    {
      title: '创建时间',
      dataIndex: 'created_at',
      key: 'created_at',
      width: 180,
      render: (t: string) => dayjs(t).format('YYYY-MM-DD HH:mm'),
    },
    {
      title: '操作',
      key: 'actions',
      width: 260,
      render: (_, record) => (
        <Space size="small">
          <Tooltip title="测试连接">
            <Button
              size="small"
              icon={<ApiOutlined />}
              loading={testingId === record.id}
              onClick={() => handleTestConnection(record.id)}
            >
              测试
            </Button>
          </Tooltip>
          <Tooltip title="编辑">
            <Button
              size="small"
              icon={<EditOutlined />}
              onClick={() => openEditModal(record)}
            />
          </Tooltip>
          <Popconfirm
            title="确定删除该帐号？"
            description="删除后不可恢复"
            onConfirm={() => handleDelete(record.id)}
            okText="删除"
            cancelText="取消"
            okButtonProps={{ danger: true }}
          >
            <Tooltip title="删除">
              <Button size="small" danger icon={<DeleteOutlined />} />
            </Tooltip>
          </Popconfirm>
        </Space>
      ),
    },
  ];

  // 判断当前选中的认证方式是否只有 qrcode（不需要表单提交按钮）
  const isQROnly =
    selectedProvider?.auth_methods?.length === 1 &&
    selectedProvider.auth_methods[0].type === 'qrcode';

  return (
    <Card
      title="帐号管理"
      extra={
        <Space>
          <Button icon={<ReloadOutlined />} onClick={fetchAccounts}>
            刷新
          </Button>
          <Button type="primary" icon={<PlusOutlined />} onClick={openAddModal}>
            添加帐号
          </Button>
        </Space>
      }
    >
      <Table<Account>
        rowKey="id"
        columns={columns}
        dataSource={accounts}
        loading={loading}
        pagination={{ pageSize: 20, showSizeChanger: false }}
        locale={{ emptyText: '暂无帐号，点击「添加帐号」开始' }}
      />

      <Modal
        title={editingAccount ? '编辑帐号' : '添加帐号'}
        open={modalOpen}
        onCancel={closeModal}
        width={560}
        destroyOnClose
        footer={
          isQROnly && !editingAccount
            ? null
            : [
                <Button key="cancel" onClick={closeModal}>
                  取消
                </Button>,
                <Button
                  key="submit"
                  type="primary"
                  icon={<CheckCircleOutlined />}
                  loading={submitting}
                  onClick={handleSubmit}
                >
                  {editingAccount ? '保存' : '添加'}
                </Button>,
              ]
        }
      >
        <Form form={form} layout="vertical" autoComplete="off">
          <Form.Item
            name="provider_type"
            label="网盘类型"
            rules={[{ required: true, message: '请选择网盘类型' }]}
          >
            <Select
              placeholder="选择网盘服务"
              disabled={!!editingAccount}
              onChange={handleProviderChange}
              options={providers.map((p) => ({
                value: p.name,
                label: (
                  <span>
                    <UserOutlined style={{ marginRight: 6 }} />
                    {p.display_name}
                  </span>
                ),
              }))}
            />
          </Form.Item>

          <Form.Item
            name="name"
            label="帐号名称"
            rules={[{ required: true, message: '请输入帐号名称' }]}
          >
            <Input placeholder="为该帐号起个名字，如「我的阿里云盘」" />
          </Form.Item>

          {selectedProvider && renderAuthTabs(selectedProvider.auth_methods)}
        </Form>
      </Modal>
    </Card>
  );
};
