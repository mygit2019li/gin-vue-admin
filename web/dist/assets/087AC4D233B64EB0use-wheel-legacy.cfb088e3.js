/*! 
 Build based on gin-vue-admin 
 Time : 1798035091000 */
System.register(["./087AC4D233B64EB0index-legacy.56049bf0.js"],function(e,t){"use strict";var n,a,u;return{setters:[function(e){n=e.dl,a=e.dm,u=e.bj}],execute:function(){e("u",function(e,t){var r,i=e.atEndEdge,c=e.atStartEdge,l=e.layout,o=0,d=function(e){return e<0&&c.value||e>0&&i.value};return{hasReachedEdge:d,onWheel:function(e){n(r);var i=e.deltaX,c=e.deltaY;e.shiftKey&&0!==c&&(i=c,c=0);var f="horizontal"===l.value?i:c;d(f)||(o+=f,a()||0===f||e.preventDefault(),r=u(function(){t(o),o=0}))}}})}}});
