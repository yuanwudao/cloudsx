export default {
    inArray(search, array) {
        for (var i in array) {
            if (array[i] == search) {
                return true;
            }
        }
        return false;
    },
    /**
     * php时间戳转换为js时间格式
     * @param {*} timestamp php时间戳
     * @param {*} format 时间格式,参照下方 f 对象 例如:Y-m-d H:i:s
     * @returns 
     */
    date(format,timestamp) {
        var a, jsdate = ((timestamp) ? new Date(timestamp * 1000) : new Date());
        var pad = function (n, c) {
            if ((n = n + "").length < c) {
                return new Array(++c - n.length).join("0") + n;
            } else {
                return n;
            }
        };
        var txt_weekdays = ["Sunday", "Monday", "Tuesday", "Wednesday", "Thursday", "Friday", "Saturday"];
        var txt_ordin = { 1: "st", 2: "nd", 3: "rd", 21: "st", 22: "nd", 23: "rd", 31: "st" };
        var txt_months = ["", "January", "February", "March", "April", "May", "June", "July", "August", "September", "October", "November", "December"];
        var f = {
            // Day 
            d: function () { return pad(f.j(), 2) },
            D: function () { return f.l().substr(0, 3) },
            j: function () { return jsdate.getDate() },
            l: function () { return txt_weekdays[f.w()] },
            N: function () { return f.w() + 1 },
            S: function () { return txt_ordin[f.j()] ? txt_ordin[f.j()] : 'th' },
            w: function () { return jsdate.getDay() },
            z: function () { return (jsdate - new Date(jsdate.getFullYear() + "/1/1")) / 864e5 >> 0 },
            // Week 
            W: function () {
                var a = f.z(), b = 364 + f.L() - a;
                var nd2, nd = (new Date(jsdate.getFullYear() + "/1/1").getDay() || 7) - 1;
                if (b <= 2 && ((jsdate.getDay() || 7) - 1) <= 2 - b) {
                    return 1;
                } else {
                    if (a <= 2 && nd >= 4 && a >= (6 - nd)) {
                        nd2 = new Date(jsdate.getFullYear() - 1 + "/12/31");
                        return date("W", Math.round(nd2.getTime() / 1000));
                    } else {
                        return (1 + (nd <= 3 ? ((a + nd) / 7) : (a - (7 - nd)) / 7) >> 0);
                    }
                }
            },
            // Month 
            F: function () { return txt_months[f.n()] },
            m: function () { return pad(f.n(), 2) },
            M: function () { return f.F().substr(0, 3) },
            n: function () { return jsdate.getMonth() + 1 },
            t: function () {
                var n;
                if ((n = jsdate.getMonth() + 1) == 2) {
                    return 28 + f.L();
                } else {
                    if (n & 1 && n < 8 || !(n & 1) && n > 7) {
                        return 31;
                    } else {
                        return 30;
                    }
                }
            },
            // Year 
            L: function () { var y = f.Y(); return (!(y & 3) && (y % 1e2 || !(y % 4e2))) ? 1 : 0 },
            //o not supported yet 
            Y: function () { return jsdate.getFullYear() },
            y: function () { return (jsdate.getFullYear() + "").slice(2) },
            // Time 
            a: function () { return jsdate.getHours() > 11 ? "pm" : "am" },
            A: function () { return f.a().toUpperCase() },
            B: function () {
                // peter paul koch: 
                var off = (jsdate.getTimezoneOffset() + 60) * 60;
                var theSeconds = (jsdate.getHours() * 3600) + (jsdate.getMinutes() * 60) + jsdate.getSeconds() + off;
                var beat = Math.floor(theSeconds / 86.4);
                if (beat > 1000) beat -= 1000;
                if (beat < 0) beat += 1000;
                if ((String(beat)).length == 1) beat = "00" + beat;
                if ((String(beat)).length == 2) beat = "0" + beat;
                return beat;
            },
            g: function () { return jsdate.getHours() % 12 || 12 },
            G: function () { return jsdate.getHours() },
            h: function () { return pad(f.g(), 2) },
            H: function () { return pad(jsdate.getHours(), 2) },
            i: function () { return pad(jsdate.getMinutes(), 2) },
            s: function () { return pad(jsdate.getSeconds(), 2) },
            //u not supported yet 
            // Timezone 
            //e not supported yet 
            //I not supported yet 
            O: function () {
                var t = pad(Math.abs(jsdate.getTimezoneOffset() / 60 * 100), 4);
                if (jsdate.getTimezoneOffset() > 0) t = "-" + t; else t = "+" + t;
                return t;
            },
            P: function () { var O = f.O(); return (O.substr(0, 3) + ":" + O.substr(3, 2)) },
            //T not supported yet 
            //Z not supported yet 
            // Full Date/Time 
            c: function () { return f.Y() + "-" + f.m() + "-" + f.d() + "T" + f.h() + ":" + f.i() + ":" + f.s() + f.P() },
            //r not supported yet 
            U: function () { return Math.round(jsdate.getTime() / 1000) }
        };

        // 只有这一段是自己写的,上面都是copy的
        var str = '字符串防加法';
        for (let i = 0; i < format.length; i++) {
            if(f.hasOwnProperty(format[i])){
                str += f[format[i]]();
            }else{
                str += format[i];
            }            
        }
        return str.replace('字符串防加法', '');
    },
    // 处理图片域名,部分域名未在后端处理
    imageDomain(path){
        if(!path){
            return 'http://www.91jf.com/newweb/public/images/nophoto.gif';
        }
        if(path.indexOf('http://') !== -1 || path.indexOf('https://') !== -1){
            if(path.indexOf('pic.91jf.com') != -1){
                return path.replace('pic.91jf.com', 'img.91jf.com');
            } else {
                return path;
            }
        } else {
            if(path.indexOf('attachment') !== -1 || path.indexOf('uploads') !== -1){
                return 'http://www.91jf.com'+path.replace('./', '/');
            } else {
                return 'http://img3.91jf.com'+path.replace('./', '/');
            }
        }
    },
    // 将20220304格式转换为2022-03-04
    YmdToDate(str) {
        str = str.toString();
        if (str.length !== 8) return '';
        if (isNaN(str)) return '';
        var y = str.slice(0, 4),
            m = str.slice(4, 6),
            d = str.slice(6, 8);
        return y + '-' + m + '-' + d;
    },
    htmlDecode: function (str) {
        var s = "";
        if (str.length == 0) return "";
        s = str.replace(/&amp;/g, "&");
        s = s.replace(/&lt;/g, "<");
        s = s.replace(/&gt;/g, ">");
        s = s.replace(/&nbsp;/g, " ");
        s = s.replace(/&#39;/g, "\'");
        s = s.replace(/&quot;/g, "\"");
        s = s.replace(/\\/g, " ");
        s = s.replace(/<p>/g, " ");
        s = s.replace(/<\/p>/g, " ");
        return s;
    },
    htmlEncode: function (str) {
        var s = "";
        if (!str) return "";
        s = str.replace(/&/g, "&amp;");
        s = s.replace(/</g, "&lt;");
        s = s.replace(/>/g, "&gt;");
        s = s.replace(/\s/g, " ");
        s = s.replace(/\'/g, "&#39;");
        s = s.replace(/\"/g, "&quot;");
        return s;
    },
    //获得当前日期
    getDay(day) {
        var today = new Date();
        var targetday_milliseconds = today.getTime() + 1000 * 60 * 60 * 24 * day;
        today.setTime(targetday_milliseconds); //注意，这行是关键代码
        var tYear = today.getFullYear();
        var tMonth = today.getMonth();
        var tDate = today.getDate();
        tMonth = doHandleMonth(tMonth + 1);
        tDate = doHandleMonth(tDate);
        return tYear + "-" + tMonth + "-" + tDate;
    }
}