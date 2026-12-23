/*! 
 Build based on gin-vue-admin 
 Time : 1798035091000 */
import{aN as e,bi as s,aX as o,bM as r,bN as t}from"./087AC4D233B64EB0index.fca07ab1.js";const a=e=>{if(!s(e))return o("utils/vue/vnode","[getNormalizedProps] must be a VNode"),{};const a=e.props||{},p=(s(e.type)?e.type.props:void 0)||{},u={};return Object.keys(p).forEach(e=>{r(p[e],"default")&&(u[e]=p[e].default)}),Object.keys(a).forEach(e=>{u[t(e)]=a[e]}),u},p=o=>{const r=e(o)?o:[o],t=[];return r.forEach(o=>{var r;e(o)?t.push(...p(o)):s(o)&&(null==(r=o.component)?void 0:r.subTree)?t.push(o,...p(o.component.subTree)):s(o)&&e(o.children)?t.push(...p(o.children)):s(o)&&2===o.shapeFlag?t.push(...p(o.type())):t.push(o)}),t};export{p as f,a as g};
