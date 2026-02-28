import { useState, useEffect, useCallback } from 'react';
import {
  Table, Select, Card, message, Button, Space, Tag, Tooltip, Typography,
} from 'antd';
import { CopyOutlined, ReloadOutlined } from '@ant-design/icons';
import type { ColumnsType, TablePaginationConfig } from 'antd/es/table';
import dayjs from 'dayjs';
import {
  listShares, type ShareRecord, type ListSharesParams,
} from '../api/shares';

const { Text } = Typography;

// 网盘类型颜色映射
const PROVIDER_COLOR: Record<string, string> = {
  quark:   'orange',
  '115':   'blue',
  pan123:  'green',
  aliyun:  'geekblue',
  baidu:   'volcano',
};

function ProviderTag({ type }: { type: string }) {
  return <Tag color={PROVIDER_COLOR[type] ?? 'default'}>{type}</Tag>;
}

async function copyText(text: string) {
  try {
    await navigator.clipboard.writeText(text);
    message.success('已复制到剪贴板');
  } catch {
    message.error('复制失败');
  }
}

export const HistoryPage: React.FC = () => {
  const [records, setRecords] = useState<ShareRecord[]>([]);
  const [loading, setLoading] = useState(false);
  const [total, setTotal] = useState(0);
  const [page, setPage] = useState(1);
  const [pageSize, setPageSize] = useState(20);
  const [providerFilter, setProviderFilter] = useState<string | undefined>();

  const fetchData = useCallback(async () => {
    setLoading(true);
    try {
      const params: ListSharesParams = {
        page,
        page_size: pageSize,
      };
      if (providerFilter) params.provider_type = providerFilter;
      const result = await listShares(params);
      setRecords(result.items ?? []);
      setTotal(result.total);
    } catch {
      message.error('加载分享历史失败');
    } finally {
      setLoading(false);
    }
  }, [page, pageSize, providerFilter]);

  useEffect(() => {
    fetchData();
  }, [fetchData]);

  const handleTableChange = (pagination: TablePaginationConfig) => {
    setPage(pagination.current ?? 1);
    setPageSize(pagination.pageSize ?? 20);
  };

  const handleProviderChange = (value: string | undefined) => {
    setProviderFilter(value || undefined);
    setPage(1);
  };

  const columns: ColumnsType<ShareRecord> = [
    {
      title: '网盘类型',
      dataIndex: 'provider_type',
      key: 'provider_type',
      width: 110,
      render: (type: string) => <ProviderTag type={type} />,
    },
    {
      title: '文件 ID',
      dataIndex: 'file_ids',
      key: 'file_ids',
      width: 200,
      ellipsis: true,
      render: (ids: string) => (
        <Tooltip title={ids}>
          <Text style={{ maxWidth: 180 }} ellipsis>{ids}</Text>
        </Tooltip>
      ),
    },
    {
      title: '分享链接',
      dataIndex: 'share_url',
      key: 'share_url',
      ellipsis: true,
      render: (url: string) => (
        <Space>
          <Tooltip title={url}>
            <a
              href={url}
              target="_blank"
              rel="noopener noreferrer"
              style={{
                maxWidth: 240,
                display: 'inline-block',
                overflow: 'hidden',
                textOverflow: 'ellipsis',
                whiteSpace: 'nowrap',
              }}
            >
              {url}
            </a>
          </Tooltip>
          <Button
            type="text"
            size="small"
            icon={<CopyOutlined />}
            onClick={() => copyText(url)}
          />
        </Space>
      ),
    },
    {
      title: '密码',
      dataIndex: 'share_pwd',
      key: 'share_pwd',
      width: 100,
      render: (pwd: string) =>
        pwd ? (
          <Space>
            <Text code>{pwd}</Text>
            <Button
              type="text"
              size="small"
              icon={<CopyOutlined />}
              onClick={() => copyText(pwd)}
            />
          </Space>
        ) : (
          <Text type="secondary">无</Text>
        ),
    },
    {
      title: '创建时间',
      dataIndex: 'created_at',
      key: 'created_at',
      width: 170,
      render: (t: string) => dayjs(t).format('YYYY-MM-DD HH:mm:ss'),
    },
    {
      title: '操作',
      key: 'action',
      width: 120,
      render: (_, record) => {
        const parts = [record.share_url];
        if (record.share_pwd) parts.push(`密码: ${record.share_pwd}`);
        const full = parts.join('\n');
        return (
          <Button
            type="link"
            size="small"
            icon={<CopyOutlined />}
            onClick={() => copyText(full)}
          >
            一键复制
          </Button>
        );
      },
    },
  ];

  return (
    <div style={{ padding: 24 }}>
      <Card
        title="分享历史"
        extra={
          <Space>
            <Select
              allowClear
              placeholder="按网盘类型筛选"
              style={{ width: 180 }}
              value={providerFilter}
              onChange={handleProviderChange}
              options={[
                { label: '夸克', value: 'quark' },
                { label: '115', value: '115' },
                { label: '123 云盘', value: 'pan123' },
                { label: '阿里云盘', value: 'aliyun' },
                { label: '百度网盘', value: 'baidu' },
              ]}
            />
            <Button icon={<ReloadOutlined />} onClick={fetchData}>
              刷新
            </Button>
          </Space>
        }
      >
        <Table<ShareRecord>
          rowKey="id"
          columns={columns}
          dataSource={records}
          loading={loading}
          pagination={{
            current: page,
            pageSize,
            total,
            showSizeChanger: true,
            showQuickJumper: true,
            showTotal: (t) => `共 ${t} 条记录`,
            pageSizeOptions: ['10', '20', '50'],
          }}
          onChange={handleTableChange}
          scroll={{ x: 900 }}
        />
      </Card>
    </div>
  );
};
