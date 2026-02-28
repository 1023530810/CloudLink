import { useState, useEffect, useCallback } from 'react';
import {
  Card, Form, Select, Input, InputNumber, Button, Space, Typography,
  message, Result, Divider, Spin,
} from 'antd';
import {
  ShareAltOutlined, CopyOutlined, LockOutlined,
  PlusOutlined, LinkOutlined,
} from '@ant-design/icons';
import { listAccounts, type Account } from '../api/accounts';
import { createShare, type ShareRecord } from '../api/shares';

const { TextArea } = Input;
const { Text, Paragraph } = Typography;

interface ShareFormValues {
  account_id: number;
  file_ids_text: string;
  password?: string;
  expire_days?: number;
  description?: string;
}

export const SharePage: React.FC = () => {
  const [form] = Form.useForm<ShareFormValues>();
  const [accounts, setAccounts] = useState<Account[]>([]);
  const [loadingAccounts, setLoadingAccounts] = useState(false);
  const [submitting, setSubmitting] = useState(false);
  const [result, setResult] = useState<ShareRecord | null>(null);

  const fetchAccounts = useCallback(async () => {
    setLoadingAccounts(true);
    try {
      const list = await listAccounts();
      setAccounts(list.filter((a) => a.status === 'active'));
    } catch {
      message.error('加载帐号列表失败');
    } finally {
      setLoadingAccounts(false);
    }
  }, []);

  useEffect(() => {
    fetchAccounts();
  }, [fetchAccounts]);

  const onFinish = async (values: ShareFormValues) => {
    const fileIds = values.file_ids_text
      .split('\n')
      .map((s) => s.trim())
      .filter(Boolean);

    if (fileIds.length === 0) {
      message.warning('请输入至少一个文件 ID');
      return;
    }

    setSubmitting(true);
    setResult(null);
    try {
      const record = await createShare({
        account_id: values.account_id,
        file_ids: fileIds,
        password: values.password || undefined,
        expire_days: values.expire_days || undefined,
        description: values.description || undefined,
      });
      setResult(record);
      message.success('分享链接创建成功');
    } catch (err: unknown) {
      const msg = err instanceof Error ? err.message : '创建失败';
      message.error(msg);
    } finally {
      setSubmitting(false);
    }
  };

  const copyText = async (text: string) => {
    try {
      await navigator.clipboard.writeText(text);
      message.success('已复制');
    } catch {
      message.error('复制失败，请手动复制');
    }
  };

  const copyAll = () => {
    if (!result) return;
    const parts = [`链接: ${result.share_url}`];
    if (result.share_pwd) parts.push(`密码: ${result.share_pwd}`);
    copyText(parts.join('\n'));
  };

  const handleReset = () => {
    setResult(null);
    form.resetFields();
  };

  return (
    <div style={{ maxWidth: 640, margin: '0 auto' }}>
      <Card
        title={
          <Space>
            <ShareAltOutlined />
            <span>创建分享</span>
          </Space>
        }
      >
        <Form
          form={form}
          layout="vertical"
          onFinish={onFinish}
          disabled={submitting}
          requiredMark="optional"
        >
          <Form.Item
            name="account_id"
            label="网盘帐号"
            rules={[{ required: true, message: '请选择网盘帐号' }]}
          >
            <Select
              placeholder="选择已添加的网盘帐号"
              loading={loadingAccounts}
              notFoundContent={loadingAccounts ? <Spin size="small" /> : '暂无可用帐号'}
              showSearch
              optionFilterProp="label"
              options={accounts.map((a) => ({
                value: a.id,
                label: `${a.name}（${a.provider_type}）`,
              }))}
            />
          </Form.Item>

          <Form.Item
            name="file_ids_text"
            label="文件 ID / 路径"
            rules={[{ required: true, message: '请输入文件 ID' }]}
            extra="每行一个文件 ID 或路径"
          >
            <TextArea
              rows={4}
              placeholder={'例如：\n123456789\n/path/to/file.zip'}
            />
          </Form.Item>

          <Divider style={{ margin: '16px 0' }}>可选设置</Divider>

          <Form.Item name="password" label="分享密码">
            <Input
              prefix={<LockOutlined />}
              placeholder="留空则无密码"
              maxLength={20}
            />
          </Form.Item>

          <Form.Item name="expire_days" label="有效期（天）">
            <InputNumber
              min={1}
              max={365}
              placeholder="留空则永久有效"
              style={{ width: '100%' }}
            />
          </Form.Item>

          <Form.Item name="description" label="描述">
            <Input placeholder="可选，备注说明" maxLength={200} />
          </Form.Item>

          <Form.Item>
            <Button
              type="primary"
              htmlType="submit"
              loading={submitting}
              icon={<PlusOutlined />}
              block
              size="large"
            >
              创建分享链接
            </Button>
          </Form.Item>
        </Form>
      </Card>

      {result && (
        <Card style={{ marginTop: 16 }}>
          <Result
            status="success"
            title="分享创建成功"
            subTitle={`文件 ID: ${result.file_ids}`}
          />

          <div style={{ padding: '0 24px 24px' }}>
            <div style={{ marginBottom: 16 }}>
              <Text type="secondary">分享链接</Text>
              <div style={{ display: 'flex', alignItems: 'center', gap: 8, marginTop: 4 }}>
                <Paragraph
                  style={{ flex: 1, margin: 0, padding: '8px 12px', background: '#f5f5f5', borderRadius: 6 }}
                  ellipsis={{ rows: 2, expandable: true }}
                >
                  <LinkOutlined style={{ marginRight: 4 }} />
                  {result.share_url}
                </Paragraph>
                <Button
                  icon={<CopyOutlined />}
                  onClick={() => copyText(result.share_url)}
                >
                  复制
                </Button>
              </div>
            </div>

            {result.share_pwd && (
              <div style={{ marginBottom: 16 }}>
                <Text type="secondary">分享密码</Text>
                <div style={{ display: 'flex', alignItems: 'center', gap: 8, marginTop: 4 }}>
                  <Text
                    code
                    style={{ flex: 1, padding: '8px 12px', background: '#f5f5f5', borderRadius: 6 }}
                  >
                    {result.share_pwd}
                  </Text>
                  <Button
                    icon={<CopyOutlined />}
                    onClick={() => copyText(result.share_pwd)}
                  >
                    复制
                  </Button>
                </div>
              </div>
            )}

            <Space style={{ width: '100%', justifyContent: 'center', marginTop: 8 }}>
              <Button type="primary" icon={<CopyOutlined />} onClick={copyAll}>
                一键复制全部
              </Button>
              <Button onClick={handleReset}>
                创建新分享
              </Button>
            </Space>
          </div>
        </Card>
      )}
    </div>
  );
};
