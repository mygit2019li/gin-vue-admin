/*! 
 Build based on gin-vue-admin 
 Time : 1798035091000 */
import{dl as e,dm as t,bj as a}from"./087AC4D233B64EB0index.fca07ab1.js";const l=({atEndEdge:l,atStartEdge:d,layout:o},s)=>{let n,r=0;const u=e=>e<0&&d.value||e>0&&l.value;return{hasReachedEdge:u,onWheel:l=>{e(n);let{deltaX:d,deltaY:h}=l;l.shiftKey&&0!==h&&(d=h,h=0);const E="horizontal"===o.value?d:h;u(E)||(r+=E,t()||0===E||l.preventDefault(),n=a(()=>{s(r),r=0}))}}};export{l as u};
