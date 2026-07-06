import { fetchContentMediaUploadToken } from '@/service/api';
import { getAuthorization } from '@/service/request/shared';
import { getServiceBaseURL } from '@/utils/service';

type UploadInput = {
  file: File;
  usage: Api.SystemManage.ContentMediaUploadUsage;
};

const isHttpProxy = import.meta.env.DEV && import.meta.env.VITE_HTTP_PROXY === 'Y';
const { baseURL } = getServiceBaseURL(import.meta.env, isHttpProxy);

export async function uploadAdminContentMedia(input: UploadInput): Promise<string> {
  const token = await requestUploadToken(input.file, input.usage);
  if (!token.allowedMimeTypes.includes(input.file.type)) {
    throw new Error('文件类型不支持');
  }
  if (input.file.size > token.maxSizeBytes) {
    throw new Error('文件大小超出限制');
  }
  if (token.method === 'PUT') {
    await uploadByPut(input.file, token);
    if (!token.url) throw new Error('上传结果地址为空');
    return token.url;
  }
  return uploadByPost(input.file, input.usage, token);
}

async function requestUploadToken(file: File, usage: Api.SystemManage.ContentMediaUploadUsage) {
  const { error, data } = await fetchContentMediaUploadToken({
    fileName: file.name,
    mimeType: file.type || 'application/octet-stream',
    sizeBytes: file.size,
    usage
  });
  if (error || !data) {
    throw new Error(error?.message || '获取上传凭证失败');
  }
  return data;
}

async function uploadByPut(file: File, token: Api.SystemManage.ContentMediaUploadToken) {
  const response = await fetch(token.uploadUrl, {
    method: 'PUT',
    headers: token.headers,
    body: file
  });
  if (!response.ok) {
    throw new Error(`上传失败：${response.status}`);
  }
}

async function uploadByPost(
  file: File,
  usage: Api.SystemManage.ContentMediaUploadUsage,
  token: Api.SystemManage.ContentMediaUploadToken
) {
  const formData = new FormData();
  formData.append(token.fieldName || 'file', file);
  formData.append('usage', usage);
  const response = await fetch(resolveUploadURL(token.uploadUrl), {
    method: 'POST',
    headers: postUploadHeaders(token.headers),
    body: formData
  });
  const payload = (await response.json()) as App.Service.Response<Api.SystemManage.ContentMediaUploadResult>;
  if (!response.ok || payload.code !== import.meta.env.VITE_SERVICE_SUCCESS_CODE) {
    throw new Error(payload.msg || `上传失败：${response.status}`);
  }
  if (!payload.data?.url) {
    throw new Error('上传结果地址为空');
  }
  return payload.data.url;
}

function resolveUploadURL(uploadUrl: string) {
  if (/^https?:\/\//i.test(uploadUrl)) {
    return uploadUrl;
  }
  return `${baseURL.replace(/\/$/, '')}/${uploadUrl.replace(/^\//, '')}`;
}

function postUploadHeaders(headers: Record<string, string>) {
  return {
    ...headers,
    Authorization: getAuthorization() || headers.Authorization || ''
  };
}
