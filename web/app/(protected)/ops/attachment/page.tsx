"use client";

import { ListPage } from "@/components/common/list-page";
import { PERMISSIONS } from "@/types/auth";
import { Suspense, useState } from "react";
import { keepPreviousData, useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import {
  Copy,
  ImageIcon,
  Info,
  Trash2,
  Link2,
  Upload,
} from "lucide-react";
import {
  parseAsInteger,
  parseAsString,
  useQueryStates,
} from "nuqs";
import { toast } from "sonner";

import {
  listAttachments,
  uploadAttachment,
} from "@/api/attachments";
import type { AttachmentItem, AttachmentListParams } from "@/api/attachments";
import { ApiError } from "@/lib/client";
import { DeleteAttachmentDialog } from "@/components/custom/attachments/attachment-action-dialogs";
import { AttachmentDetailDialog } from "@/components/custom/attachments/attachment-detail-dialog";
import { AttachmentPreviewDialog } from "@/components/custom/attachments/attachment-preview-dialog";
import { ImportImageFromRemoteDialog } from "@/components/custom/attachments/attachment-import-image-from-remote-dialog";
import { DataPagination } from "@/components/common/data-pagination";
import { PageHeader } from "@/components/common/page-header";
import { FilterBar } from "@/components/common/filter-bar";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { DebouncedSearchInput } from "@/components/common/debounced-search-input";
import { Card, CardContent } from "@/components/ui/card";
import { Skeleton } from "@/components/ui/skeleton";
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from "@/components/ui/table";
import {
  TableEmptyRow,
  TableErrorRow,
  TableLoadingRows,
} from "@/components/common/table-states";
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@/components/ui/select";
import { usePermission } from "@/hooks/use-permission";
import { ImageUploadButton, MIME_OPTIONS } from "@/components/common/image-upload-button";
import { copyURL } from "@/lib/clipboard";
import { formatBytes, formatDateTime } from "@/lib/format";

const searchParamsConfig = {
  page: parseAsInteger.withDefault(1),
  size: parseAsInteger.withDefault(20),
  keyword: parseAsString.withDefault(""),
  mime: parseAsString.withDefault(""),
};

export default function AttachmentPage() {
  return (
    <Suspense fallback={<AttachmentPageSkeleton />}>
      <AttachmentPageContent />
    </Suspense>
  );
}

function AttachmentPageContent() {
  const queryClient = useQueryClient();
  const canDelete = usePermission(PERMISSIONS.attachmentDelete);
  const [filters, setFilters] = useQueryStates(searchParamsConfig, {
    history: "replace",
  });
  const [deleteTarget, setDeleteTarget] = useState<AttachmentItem | null>(null);
  const [previewTarget, setPreviewTarget] = useState<AttachmentItem | null>(null);
  const [detailTarget, setDetailTarget] = useState<AttachmentItem | null>(null);
  const [importOpen, setImportOpen] = useState(false);

  const params: AttachmentListParams = {
    page: filters.page,
    size: filters.size,
    keyword: filters.keyword || undefined,
    mime: filters.mime || undefined,
  };

  const attachmentsQuery = useQuery({
    queryKey: ["attachments", params],
    queryFn: () => listAttachments(params),
    placeholderData: keepPreviousData,
  });

  // 上传即落库：服务端会按内容哈希去重，并校验大小、MIME 与配额。
  const uploadMutation = useMutation({
    mutationFn: uploadAttachment,
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: ["attachments"] });
      toast.success("上传成功");
    },
    onError: (error) => {
      const message = error instanceof ApiError ? error.message : "上传失败，请稍后重试";
      toast.error("上传失败", { description: message });
    },
  });


  const copyUrl = async (attachment: AttachmentItem) => {
    if (await copyURL(attachment.url)) {
      toast.success("链接已复制");
    } else {
      toast.error("复制失败", { description: "浏览器不允许访问剪贴板。" });
    }
  };

  const errorMessage =
    attachmentsQuery.error instanceof ApiError
      ? attachmentsQuery.error.message
      : "附件列表加载失败，请稍后重试。";

  return (
    <ListPage
      header={(
      <PageHeader title="附件管理" refreshing={attachmentsQuery.isFetching} onRefresh={() => void attachmentsQuery.refetch()}>
        <Button variant="outline" onClick={() => setImportOpen(true)}>
          <Link2 className="size-4" />
          导入地址
        </Button>
        <ImageUploadButton
          label="上传图片"
          icon={<Upload className="size-4" />}
          uploading={uploadMutation.isPending}
          hint=""
          onFile={(file) => uploadMutation.mutate(file)}
        />
      </PageHeader>
      )}
      filters={(
      <FilterBar onReset={() => setFilters({ page: 1, keyword: "", mime: "" })}>
        <DebouncedSearchInput
          value={filters.keyword}
          onSearch={(keyword) => setFilters({ page: 1, keyword })}
          placeholder="文件名或存储路径"
          aria-label="搜索附件"
          isSearching={attachmentsQuery.isFetching}
          containerClassName="w-full sm:w-[360px]"
        />
        <Select
          value={filters.mime || "all"}
          onValueChange={(value) =>
            setFilters({ page: 1, mime: value === "all" ? "" : value })
          }
        >
          <SelectTrigger className="w-full sm:w-[150px]">
            <SelectValue placeholder="类型" />
          </SelectTrigger>
          <SelectContent>
            <SelectItem value="all">全部类型</SelectItem>
            {MIME_OPTIONS.map((option) => (
              <SelectItem key={option.value} value={option.value}>
                {option.label}
              </SelectItem>
            ))}
          </SelectContent>
        </Select>
      </FilterBar>
      )}
    >

      <Card>
        <CardContent className="space-y-4">
          <div className="rounded-xl border">
            <Table>
              <TableHeader>
                <TableRow>
                  <TableHead>附件</TableHead>
                  <TableHead>类型</TableHead>
                  <TableHead>存储驱动</TableHead>
                  <TableHead>存储桶</TableHead>
                  <TableHead>大小</TableHead>
                  <TableHead>上传人</TableHead>
                  <TableHead>来源</TableHead>
                  <TableHead>上传时间</TableHead>
                  <TableHead className="text-right">操作</TableHead>
                </TableRow>
              </TableHeader>
              <TableBody>
                {attachmentsQuery.isPending ? (
                  <TableLoadingRows colSpan={9} rows={6} />
                ) : attachmentsQuery.isError && !attachmentsQuery.data ? (
                  <TableErrorRow
                    colSpan={9}
                    message={errorMessage}
                    onRetry={() => void attachmentsQuery.refetch()}
                  />
                ) : ((attachmentsQuery.data?.list ?? []).length) === 0 ? (
                  <TableEmptyRow
                    colSpan={9}
                    title="还没有附件"
                    description="上传一张图片开始使用。"
                    icon={ImageIcon}
                  />
                ) : (
                  attachmentsQuery.data?.list.map((attachment) => (
                    <TableRow key={attachment.id}>
                      <TableCell>
                        <div className="flex items-center gap-3">
                          {attachment.mime.startsWith("image/") ? (
                            <button
                              type="button"
                              className="bg-muted flex size-10 shrink-0 items-center justify-center overflow-hidden rounded-md"
                              aria-label={`预览 ${attachment.name}`}
                              onClick={() => setPreviewTarget(attachment)}
                            >
                              {/* eslint-disable-next-line @next/next/no-img-element */}
                              <img
                                src={attachment.url}
                                alt=""
                                className="size-full object-cover"
                                loading="lazy"
                              />
                            </button>
                          ) : (
                            <div className="bg-muted flex size-10 shrink-0 items-center justify-center overflow-hidden rounded-md">
                              <ImageIcon className="text-muted-foreground size-4" />
                            </div>
                          )}
                          <div className="min-w-0">
                            <p
                              className="truncate text-sm font-medium"
                              title={attachment.name}
                            >
                              {attachment.name}
                            </p>
                            <p className="text-muted-foreground truncate text-xs">
                              {attachment.path}
                            </p>
                          </div>
                          {attachment.deduplicated ? (
                            <Badge
                              variant="secondary"
                              className="shrink-0 text-[10px]"
                            >
                              秒传
                            </Badge>
                          ) : null}
                        </div>
                      </TableCell>
                      <TableCell>
                        <Badge
                          variant="outline"
                          className="font-mono text-[10px] font-normal"
                        >
                          {attachment.mime}
                        </Badge>
                      </TableCell>
                      <TableCell>
                        <Badge variant="outline" className="font-mono text-[10px] font-normal">
                          {attachment.driver || "-"}
                        </Badge>
                      </TableCell>
                      <TableCell>
                        <span className="text-muted-foreground font-mono text-xs">
                          {attachment.bucket || "-"}
                        </span>
                      </TableCell>
                      <TableCell>{formatBytes(attachment.size)}</TableCell>
                      <TableCell>
                        {attachment.uploaderName ||
                          `#${attachment.uploaderId}`}
                      </TableCell>
                      <TableCell>
                        <Badge variant={attachment.uploaderType === 2 ? "secondary" : "outline"}>
                          {attachment.uploaderType === 2 ? "用户" : "账号"}
                        </Badge>
                      </TableCell>
                      <TableCell>{formatDateTime(attachment.createdAt)}</TableCell>
                      <TableCell>
                        <div className="flex items-center justify-end gap-1">
                          <Button
                            type="button"
                            variant="ghost"
                            size="icon"
                            className="size-8"
                            aria-label="详情"
                            onClick={() => setDetailTarget(attachment)}
                          >
                            <Info className="size-3.5" />
                          </Button>
                          <Button
                            type="button"
                            variant="ghost"
                            size="icon"
                            className="size-8"
                            aria-label="复制链接"
                            onClick={() => void copyUrl(attachment)}
                          >
                            <Copy className="size-3.5" />
                          </Button>
                          {canDelete ? (
                            <Button
                              type="button"
                              variant="ghost"
                              size="icon"
                              className="text-destructive hover:text-destructive size-8"
                              aria-label="删除附件"
                              onClick={() => setDeleteTarget(attachment)}
                            >
                              <Trash2 className="size-3.5" />
                            </Button>
                          ) : null}
                        </div>
                      </TableCell>
                    </TableRow>
                  ))
                )}
              </TableBody>
            </Table>
          </div>

          <DataPagination
            page={filters.page}
            size={filters.size}
            total={attachmentsQuery.data?.total ?? 0}
            isFetching={attachmentsQuery.isFetching}
            onPageChange={(page) => setFilters({ page })}
            onSizeChange={(size) => setFilters({ page: 1, size })}
          />
        </CardContent>
      </Card>

      <ImportImageFromRemoteDialog open={importOpen} onOpenChange={setImportOpen} />

      <AttachmentPreviewDialog
        open={Boolean(previewTarget)}
        onOpenChange={(open) => {
          if (!open) setPreviewTarget(null);
        }}
        attachment={previewTarget}
      />
      <AttachmentDetailDialog
        open={Boolean(detailTarget)}
        onOpenChange={(open) => {
          if (!open) setDetailTarget(null);
        }}
        attachment={detailTarget}
      />

      <DeleteAttachmentDialog
        open={Boolean(deleteTarget)}
        onOpenChange={(open) => {
          if (!open) setDeleteTarget(null);
        }}
        attachment={deleteTarget}
      />
    </ListPage>
  );
}

function AttachmentPageSkeleton() {
  return (
    <div className="space-y-5">
      <Skeleton className="h-[72px] rounded-xl" />
      <Skeleton className="h-[420px] rounded-xl" />
    </div>
  );
}
