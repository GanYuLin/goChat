// API 模块统一导出文件
export * from './axiosFun';
export * from './petApi';
export * from './userMG';

// 默认导出所有API
import * as axiosFun from './axiosFun';
import * as petApi from './petApi';

export default {
  ...axiosFun,
  ...petApi
};
