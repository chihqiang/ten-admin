/** UI 协议页面。 */
export interface TenUIPage {
  /** 协议版本。 */
  version: string;
  /** 页面标题。 */
  title?: string;
  /** 页面访问权限。 */
  permission?: string;
  /** 页面级数据源，供 stats/chart 等节点共用。 */
  dataSource?: TenUIDataSource;
  /** 页面根布局节点。 */
  layout: TenUINode;
}

/** UI 协议节点。 */
export interface TenUINode {
  /** 组件类型。 */
  type: string;
  /** 节点唯一标识，用于插槽和调试。 */
  id?: string;
  /** 组件属性。 */
  props?: Record<string, unknown>;
  /** 默认子节点。 */
  children?: TenUINode[];
  /** 命名插槽，例如 toolbar。 */
  slots?: Record<string, TenUINode[]>;
  /** 节点级操作。 */
  actions?: TenUIAction[];
  /** 节点显示权限。 */
  permission?: string;
}

/** UI 协议操作。 */
export interface TenUIAction {
  /** 操作类型：create/edit/delete/navigate 等。 */
  type: string;
  /** 按钮或操作文案。 */
  label: string;
  /** 执行权限。 */
  permission?: string;
  /** 提交接口。 */
  api?: string;
  /** HTTP 方法。 */
  method?: string;
  /** 二次确认文案。 */
  confirm?: string;
  /** 跳转地址。 */
  navigate?: string;
  /** 扩展参数。 */
  props?: Record<string, unknown>;
}

/** 协议列表筛选项。 */
export interface TenUIFilter {
  /** 提交给数据接口的字段名。 */
  field: string;
  /** 筛选项显示文案。 */
  label?: string;
  /** 控件类型。 */
  type: "search" | "date" | "select";
  /** 下拉选项动态接口。 */
  optionsApi?: string;
}

/** 协议列表列。 */
export interface TenUIColumn {
  /** 行数据字段名。 */
  field: string;
  /** 列标题。 */
  label: string;
  /** 单元格格式化方式。 */
  format?: "text" | "userId" | "date" | "datetime" | "number" | "money" | "enum";
  /** 枚举值对应的显示文案。 */
  options?: Array<{ label: string; value: string }>;
}

/** 页面数据源。 */
export interface TenUIDataSource {
  /** 数据接口地址。 */
  url: string;
  /** 请求方法，默认 GET。 */
  method?: string;
  /** 分页模式：page/array/none。 */
  pagination?: string;
  /** 行主键字段。 */
  rowKey?: string;
}
