// Toàn bộ chữ tiếng Việt của trang landing.
// en.ts phải có đúng các khóa như file này (TypeScript sẽ báo lỗi nếu thiếu).
// Mảng được xếp cùng thứ tự với dữ liệu trong src/lib/landing-data.ts.

import appVi from "./app.vi";

// Bộ chữ tiếng Việt
const vi = {
  meta: { title: "Ngân hàng số DAIVI" },
  cur: "₫", // đơn vị tiền sau số
  curShort: "₫", // dùng trên màn hình điện thoại minh họa (chỗ hẹp)
  common: {
    errTitle: "Có lỗi xảy ra",
    errSub:
      "Phần này chưa tải được. Bạn thử lại, dữ liệu đã nhập không bị mất.",
    retry: "Thử lại",
    nfTitle: "Không tìm thấy trang",
    nfSub: "Trang bạn tìm không tồn tại hoặc đã được chuyển đi.",
    home: "Về trang chủ",
    noPrint: "DAIVI không cho phép in hoặc lưu nội dung trang này.",
    noShot: "Vì lý do bảo mật, DAIVI không cho phép chụp màn hình.",
  },
  nav: {
    links: ["Tính năng", "Thẻ", "Lãi suất", "Bảo mật", "ATM"],
    menu: "Mở menu",
    lang: "Đổi ngôn ngữ",
    theme: "Đổi giao diện sáng tối",
    support: "Hỗ trợ",
    open: "Mở tài khoản",
    login: "Đăng nhập",
  },
  hero: {
    title: "Chuyển tiền an toàn, xác nhận bằng khuôn mặt",
    sub: "Chuyển nhanh 24/7 qua số tài khoản hoặc VietQR. Giao dịch lớn được xác nhận ngay trên điện thoại của bạn, đúng quy định sinh trắc học của Ngân hàng Nhà nước.",
    open: "Mở tài khoản trong 5 phút",
    explore: "Khám phá tính năng",
    confirm: "Xác nhận chuyển tiền",
    to: "Đến Trần Thị Mai, Ngân hàng nhận",
    look: "Nhìn thẳng vào camera",
    done: "Đã xác nhận thành công",
    faceBtn: "Xác nhận bằng khuôn mặt",
    scroll: "Cuộn xuống",
  },
  features: {
    title: "Mọi thứ bạn cần, trượt qua trong một lần cuộn",
    sub: "Cuộn xuống để xem các tính năng chính của DAIVI.",
    items: [
      [
        "Chuyển nhanh 24/7",
        "Chuyển qua số tài khoản hoặc VietQR, tới ngay cả cuối tuần.",
      ],
      [
        "Thanh toán hóa đơn",
        "Điện, nước, internet. Đặt tự động trả khi đến hạn.",
      ],
      ["Hũ tiết kiệm", "Đặt mục tiêu, chọn ngày đích, tự trích mỗi tháng."],
      [
        "Quản lý chi tiêu",
        "Tự phân loại giao dịch, đặt ngân sách và nhận cảnh báo.",
      ],
      [
        "Xác thực khuôn mặt",
        "Giao dịch lớn được xác nhận bằng sinh trắc học trên điện thoại.",
      ],
      [
        "Thông báo tức thì",
        "Biến động số dư và cảnh báo đăng nhập mới gửi ngay cho bạn.",
      ],
    ],
  },
  transfer: {
    title: "Chuyển tiền an toàn qua từng lớp xác thực",
    steps: [
      {
        t: "1. Nhập thông tin",
        d: "Chọn người nhận, nhập số tiền và kiểm tra tên hiển thị.",
      },
      {
        t: "2. Nhập mã OTP",
        d: "Mã OTP gồm 6 số được gửi về tin nhắn điện thoại của bạn.",
      },
      {
        t: "3. Xác thực khuôn mặt",
        tag: "Khi vượt ngưỡng",
        d: "Bắt buộc khi chuyển trên 10 triệu đồng/lần hoặc tổng trên 20 triệu đồng/ngày, hoặc giao dịch bất thường.",
      },
      { t: "4. Nhập mã PIN", d: "Mã PIN 6 số, bước xác nhận cuối cùng." },
      {
        t: "5. Hoàn tất",
        d: "Nhận biên lai và thông báo biến động số dư tức thì.",
      },
    ],
    // chữ trên màn hình điện thoại
    screen: "Chuyển tiền",
    receiver: "Người nhận",
    amount: "Số tiền",
    note: "Nội dung",
    noteVal: "Tiền nhà tháng 11",
    next: "Tiếp tục",
    otpTitle: "Nhập mã OTP",
    otpSent: "Mã gồm 6 số đã gửi qua tin nhắn tới 09xx xxx 123",
    resend: "Gửi lại mã sau 00:45",
    confirm: "Xác nhận chuyển tiền",
    look: "Nhìn thẳng vào camera",
    done: "Đã xác nhận thành công",
    pinTitle: "Nhập mã PIN",
    pinSub: "Mã PIN 6 số xác nhận giao dịch",
    success: "Chuyển tiền thành công!",
    words: "Mười lăm triệu đồng",
    from: "Từ",
    to: "Đến",
    at: "Chuyển lúc",
    atVal: "28/11/2026, 09:41:07",
    fee: "Phí",
    free: "Miễn phí",
    txId: "Mã giao dịch",
    content: "NGUYEN VAN AN CHUYEN TIEN",
    close: "Đóng",
    share: "Chia sẻ",
    toast1: "Biến động số dư",
    toast1v: "lúc 09:41",
    toast2: "Số dư khả dụng",
    toast3: "Xác thực khuôn mặt",
    toast3v: "Thành công",
    // màn hình điện thoại (bản chi tiết)
    stepOf: (i: number, n: number) => `Bước ${i}/${n}`,
    fromAcc: "Từ tài khoản",
    accName: "Tài khoản thanh toán",
    balance: "Số dư",
    verified: "Đã xác minh tên người nhận",
    quick: ["500 nghìn", "1 triệu", "5 triệu"],
    napas: "Chuyển nhanh 24/7 qua NAPAS",
    otpHead: "Xác thực giao dịch",
    faceHead: "Xác thực khuôn mặt",
    faceNeed: "Giao dịch trên 10 triệu đồng cần xác thực khuôn mặt",
    tips: ["Đủ ánh sáng", "Không đeo kính râm"],
    pinHead: "Xác nhận cuối",
    toName: "Trần Thị Mai",
    toBank: "Ngân hàng nhận",
  },
  cards: {
    title: "Thẻ DAIVI mang hoa văn trống đồng Đại Việt",
    flip: (name: string) => `${name}, bấm để lật`,
    items: [
      {
        title: "Thẻ ghi nợ",
        desc: "Dùng hằng ngày, trừ tiền trực tiếp từ tài khoản thanh toán.",
        items: [
          "3 hạng: Nội địa chip, Visa Debit, Visa Platinum Debit",
          "Mở online, dùng thẻ số ngay trong ứng dụng",
          "Rút tiền ATM, quẹt thẻ và thanh toán QR",
          "Khóa, mở khóa thẻ và đặt hạn mức trong ứng dụng",
        ],
      },
      {
        title: "Thẻ tín dụng",
        desc: "Chi tiêu trước, trả sau, theo dõi hạn mức và kỳ thanh toán dễ dàng.",
        items: [
          "3 hạng: Classic, Platinum, Signature",
          "Hạn mức từ 10 triệu đến trên 300 triệu đồng",
          "Miễn lãi tối đa 45 ngày",
          "Trả góp 3 đến 12 tháng, phí từ 0,9%",
        ],
      },
      {
        title: "Thẻ Platinum",
        desc: "Visa Platinum Debit cho khách hàng thân thiết, hạn mức cao hơn.",
        items: [
          "Hạn mức chi tiêu đến 200 triệu đồng mỗi ngày",
          "Phí giao dịch ngoại tệ 1,9%",
          "Bật, tắt giao dịch nước ngoài cho từng thẻ",
          "Ưu tiên phục vụ tại quầy",
        ],
      },
      {
        title: "Thẻ phi vật lý",
        desc: "Thẻ chỉ có trong ứng dụng, dùng mua sắm online, hạn chế rủi ro lộ thẻ chính.",
        items: [
          "Tạo trong vài giây, dùng ngay trên ứng dụng",
          "Đặt hạn mức riêng, khóa hoặc xóa bất cứ lúc nào",
          "Số thẻ khác thẻ chính, an toàn khi thanh toán online",
          "Phí phát hành: 0 ₫",
        ],
      },
    ],
  },
  open: {
    title: "Mở tài khoản trong 7 bước, không cần đến quầy",
    steps: [
      [
        "1. Tải ứng dụng và chọn Đăng ký",
        "Tải DAIVI từ kho ứng dụng, chọn Đăng ký tài khoản.",
      ],
      ["2. Nhập số điện thoại", "Nhập số điện thoại và xác thực bằng mã OTP."],
      ["3. Tạo mật khẩu", "Đặt mật khẩu đăng nhập cho ứng dụng."],
      [
        "4. Chụp CCCD hoặc dùng VNeID",
        "Chụp hai mặt căn cước, hoặc xác thực qua VNeID mức 2.",
      ],
      [
        "5. Quét chip NFC",
        "Đặt CCCD sát điện thoại để đọc chip. Dùng VNeID thì bỏ qua bước này.",
      ],
      [
        "6. Xác thực khuôn mặt",
        "So khớp với ảnh trong chip hoặc dữ liệu VNeID.",
      ],
      [
        "7. Xác nhận và gửi hồ sơ",
        "Đồng ý điều khoản, gửi hồ sơ và nhận số tài khoản qua SMS.",
      ],
    ],
  },
  calc: {
    title: "Tính nhanh tiền lãi của bạn",
    saving: "Tiết kiệm",
    loan: "Vay tiêu dùng",
    amount: "Số tiền",
    term: "Kỳ hạn",
    rate: "Lãi suất",
    months: "tháng",
    perYear: "%/năm",
    million: "triệu",
    billion: "tỷ",
    note: "Kết quả ước tính theo lãi suất đang chọn. Số tiền thực nhận theo hợp đồng.",
    svA: "Tiền lãi nhận được",
    svB: "Tổng nhận cuối kỳ",
    lnA: "Trả mỗi tháng (dư nợ giảm dần)",
    lnB: "Tổng lãi phải trả",
    principal: "Gốc",
    interest: "Lãi",
    open: "Mở tài khoản",
  },
  rates: {
    title: "Lãi suất và tỷ giá hôm nay",
    live: "Tự cập nhật",
    fxVer: (time: string, n: number) =>
      `Tỷ giá cập nhật lúc ${time}, lần ${n} trong ngày`,
    updated: (time: string, date: string) =>
      `Số liệu thay đổi lần cuối lúc ${time} ngày ${date}`,
    fxDate: (d: string) => `Tỷ giá trung tâm ngày ${d}`,
    err: "Chưa tải được lãi suất và tỷ giá.",
    retry: "Thử lại",
    depTitle: "Lãi suất tiền gửi online",
    depFilters: ["Tất cả", "Ngắn hạn", "Dài hạn"],
    term: "Kỳ hạn",
    rate: "Lãi suất %/năm",
    change: "Thay đổi",
    spark: "7 kỳ",
    months: (n: number) => `${n} tháng`,
    fxTitle: "Tỷ giá ngoại tệ",
    fxFilters: ["Tất cả", "Tăng", "Giảm"],
    currency: "Ngoại tệ",
    buy: "Mua (₫)",
    sell: "Bán (₫)",
  },
  pots: {
    title: "Gom tiền cho Tết bằng hũ tiết kiệm riêng",
    sub: "Đặt mục tiêu, chọn ngày đích, và để DAIVI tự trích mỗi tháng.",
    listAria: "Danh sách hũ tiết kiệm",
    create: "Tạo hũ tiết kiệm",
    ringAria: "Tiến độ hũ đang chọn",
    names: ["Tết Đinh Mùi", "Quỹ khẩn cấp", "Mua xe"],
    ends: ["Đến 05/02/2027", "Không giới hạn", "Đến 01/06/2028"],
    unit: "triệu",
    unitShort: "tr",
    monthly: (v: string) => `Góp ${v} triệu/tháng`,
    month: (m: number) => `T${m}`,
    now: "hiện tại",
    projected: (m: string) => `${m} (dự kiến)`,
    saved: "Đã góp",
    willSave: "Dự kiến góp",
    missing: "Còn thiếu",
    perMonth: "Góp hằng tháng",
    eta: "Dự kiến đạt",
    reached: "Đã đạt mục tiêu",
    etaVal: (m: number, y: number, k: number) => `T${m}/${y} (sau ${k} tháng)`,
    chart: "Số dư hũ qua các tháng (triệu đồng)",
    add05: "+500.000",
    add1: "+1 triệu",
    add2: "+2 triệu",
    reset: "Đặt lại",
    capProj: (m: string, v: string, mo: string) =>
      `${m}: dự kiến ${v} triệu nếu bạn góp đều ${mo} triệu mỗi tháng.`,
    capNow: (m: string, v: string) =>
      `${m}: số dư hũ ${v} triệu. Bấm tháng khác, hoặc thêm tiền để xem biểu đồ thay đổi.`,
  },
  security: {
    title: "An toàn là mặc định, không phải tùy chọn",
    sub: "Mỗi giao dịch đều qua nhiều lớp bảo vệ. Bạn có thể thử mã Smart OTP và xem từng chuẩn bảo mật bên dưới.",
    otp: "Mã Smart OTP",
    otpSub: "Mã chạy thử, không dùng để giao dịch",
    sec: "giây",
    otpNote: "Tự đổi mã sau mỗi 30 giây",
    copy: "Sao chép mã",
    copied: "Đã sao chép",
    stats: [
      {
        pre: "",
        n: 5,
        post: " phút",
        d: "Mở tài khoản online bằng CCCD gắn chip hoặc VNeID.",
      },
      {
        pre: "",
        n: 24,
        post: "/7",
        d: "Chuyển tiền nhanh mọi ngày trong tuần.",
      },
      {
        pre: "",
        n: 2,
        post: " lớp",
        d: "Mã OTP, cộng xác thực khuôn mặt khi vượt ngưỡng.",
      },
      {
        pre: ">",
        n: 10,
        post: " tr",
        d: "Giao dịch trên ngưỡng này cần sinh trắc học.",
      },
    ],
    tabsAria: "Chuẩn bảo mật",
    badges: [
      [
        "Sinh trắc học",
        "Giao dịch trên 10 triệu đồng mỗi lần hoặc tổng trên 20 triệu đồng mỗi ngày cần xác thực khuôn mặt, theo Quyết định 2345/QĐ-NHNN.",
      ],
      [
        "Bảo mật thông tin",
        "Dữ liệu được mã hóa khi truyền đi và khi lưu trữ. Mọi thao tác quan trọng đều được ghi nhật ký.",
      ],
      [
        "Bảo mật thẻ",
        "Thẻ chip, mã hóa số thẻ khi thanh toán trực tuyến, khóa và mở khóa thẻ ngay trong ứng dụng.",
      ],
      [
        "Liên ngân hàng",
        "Chuyển nhanh liên ngân hàng 24/7 qua NAPAS, trạng thái giao dịch cập nhật theo thời gian thực.",
      ],
    ],
  },
  fraud: {
    title: "Cảnh báo lừa đảo và mẹo bảo mật",
    alert:
      "Ngân hàng không bao giờ gọi điện hoặc nhắn tin hỏi mật khẩu, mã PIN hay mã OTP của bạn.",
    tips: [
      [
        "Không chia sẻ mã OTP",
        "Ngân hàng không bao giờ hỏi mã OTP, mật khẩu hay mã PIN của bạn qua điện thoại hoặc tin nhắn.",
      ],
      [
        "Không bấm đường link lạ",
        "Chỉ đăng nhập qua ứng dụng DAIVI hoặc trang web chính thức, kiểm tra kỹ tên miền.",
      ],
      [
        "Kiểm tra tên người nhận",
        "Đối chiếu tên hiển thị trước khi xác nhận giao dịch, nhất là khi chuyển số tiền lớn.",
      ],
      [
        "Nghi ngờ thì gọi tổng đài",
        "Dừng giao dịch và liên hệ tổng đài chính thức khi có dấu hiệu bất thường.",
      ],
    ],
    quizHead: (i: number, n: number) =>
      `Kiểm tra nhanh nhận biết lừa đảo (${i}/${n})`,
    quiz: [
      [
        "Một người tự xưng nhân viên ngân hàng gọi điện, yêu cầu bạn đọc mã OTP để hủy giao dịch lạ.",
        "Đây là lừa đảo. Ngân hàng không bao giờ hỏi mã OTP qua điện thoại.",
      ],
      [
        "Bạn nhận tin nhắn từ đầu số chính thức của ngân hàng báo biến động số dư ngay sau khi bạn vừa chuyển tiền.",
        "Bình thường. Đây là thông báo biến động số dư của giao dịch bạn vừa thực hiện.",
      ],
      [
        "Một tin nhắn kèm đường link lạ yêu cầu đăng nhập để nhận quà tri ân khách hàng.",
        "Đây là lừa đảo. Chỉ đăng nhập qua ứng dụng hoặc trang web chính thức.",
      ],
    ],
    scam: "Đây là lừa đảo",
    normal: "Bình thường",
    right: "Chính xác. ",
    wrong: "Chưa đúng. ",
    next: "Câu tiếp theo",
    result: "Xem kết quả",
    done: "Hoàn thành",
    score: (s: number, n: number) => `Bạn trả lời đúng ${s}/${n} câu.`,
    again: "Làm lại",
  },
  promos: {
    title: "Ưu đãi và khuyến mãi",
    more: "Xem chi tiết",
    cats: {
      all: "Tất cả",
      cashback: "Hoàn tiền",
      card: "Thẻ",
      saving: "Tiết kiệm",
      loan: "Vay",
      service: "Dịch vụ",
    },
    items: [
      {
        title: "Hoàn tiền 5% khi thanh toán hóa đơn",
        desc: "Áp dụng cho hóa đơn điện, nước, internet trên ứng dụng.",
        badge: "Hoàn tiền 5%",
        left: "Còn 12 ngày",
      },
      {
        title: "Miễn phí mở thẻ phi vật lý",
        desc: "Mở thẻ online, nhận thẻ ngay trong ứng dụng.",
        badge: "Miễn phí mở thẻ",
        left: "Còn 30 ngày",
      },
      {
        title: "Tặng lãi suất khi gửi hũ Tết",
        desc: "Cộng thêm lãi suất cho hũ tiết kiệm tạo trước dịp Tết.",
        badge: "Hũ Tết +0,3%/năm",
        left: "Đến 15/01",
      },
      {
        title: "Hoàn tiền 1% khi chi tiêu bằng thẻ ghi nợ",
        desc: "Áp dụng giao dịch QR và POS, tối đa 200.000 ₫ mỗi tháng.",
        badge: "Hoàn tiền 1%",
        left: "Còn 20 ngày",
      },
      {
        title: "Giảm lãi suất vay cho khách hàng mới",
        desc: "Giảm lãi suất trong 6 tháng đầu cho khoản vay giải ngân online.",
        badge: "Giảm lãi vay",
        left: "Còn 45 ngày",
      },
      {
        title: "Miễn phí chuyển tiền quốc tế lần đầu",
        desc: "Miễn phí dịch vụ cho giao dịch chuyển tiền quốc tế đầu tiên.",
        badge: "Miễn phí lần đầu",
        left: "Còn 60 ngày",
      },
    ],
  },
  svc: {
    title: "Bảo hiểm, chuyển tiền quốc tế và kiều hối",
    more: "Tìm hiểu thêm",
    items: [
      [
        "Bảo hiểm",
        "Bảo hiểm sức khỏe, nhân thọ và tài sản, đăng ký ngay trong ứng dụng.",
      ],
      [
        "Chuyển tiền quốc tế",
        "Chuyển tiền ra nước ngoài qua SWIFT, theo dõi trạng thái từng bước.",
      ],
      ["Kiều hối", "Nhận tiền từ người thân ở nước ngoài về tài khoản DAIVI."],
    ],
  },
  atm: {
    title: "Tìm ATM và chi nhánh gần bạn",
    province: "Tỉnh, thành phố",
    district: "Quận, huyện",
    filters: ["Tất cả", "ATM", "Chi nhánh"],
    branch: "Chi nhánh",
    atm: "ATM",
    branchName: (d: string) => `DAIVI Chi nhánh ${d}`,
    atmName: (d: string, i: number) => `DAIVI ATM ${d} ${i}`,
    addr: (no: number, street: string, d: string, p: string) =>
      `Số ${no} ${street}, ${d}, ${p}`,
    open24: "Mở cửa 24/7",
    hours: "07:30 - 17:00",
    directions: "Chỉ đường",
  },
  news: {
    title: "Tin tức và thông báo",
    read: "Đọc tiếp",
    more: "Xem thêm",
    less: "Thu gọn",
    cats: {
      all: "Tất cả",
      guide: "Hướng dẫn",
      alert: "Cảnh báo",
      feature: "Tính năng mới",
      notice: "Thông báo",
    },
    titles: [
      "Hướng dẫn xác thực sinh trắc học khi chuyển tiền",
      "Cách nhận biết tin nhắn giả mạo ngân hàng",
      "Ra mắt hũ tiết kiệm theo mục tiêu trên ứng dụng",
      "Cập nhật biểu phí dịch vụ từ tháng 11",
      "Cách đặt hạn mức chuyển tiền an toàn",
      "Thẻ phi vật lý DAIVI: mua sắm online an tâm hơn",
    ],
  },
  app: {
    title: "Mang ngân hàng theo bên mình",
    sub: "Quét mã QR hoặc tải ứng dụng DAIVI. Bạn cần ứng dụng để quét chip CCCD và xác thực khuôn mặt.",
    qrAria: "Mã QR tải ứng dụng DAIVI",
    iosAria: "Tải trên App Store",
    iosSmall: "Tải về từ",
    androidAria: "Tải trên Google Play",
    androidSmall: "Tải ứng dụng trên",
    m1: "Thẻ",
    m2: "Tiết kiệm",
    m3: "Tổng số dư",
    hello: "Xin chào,",
    user: "Nguyễn Văn An",
    actions: ["Chuyển tiền", "Quét QR", "Nạp tiền", "Hóa đơn"],
    recent: "Giao dịch gần đây",
    tx: ["Trần Thị Mai", "Lương tháng 11", "Điện lực EVN"],
    today: "Hôm nay",
    yesterday: "Hôm qua",
    myCards: "Thẻ của tôi",
    cardActs: ["Khóa thẻ", "Hạn mức", "Mã PIN", "Sao kê"],
    spent: "Chi tiêu tháng này",
    limit: "Hạn mức",
    cardTx: "Giao dịch thẻ",
    cardTxs: ["Cà phê sáng", "Mua sắm online"],
    pot: "Tết 2027",
    pots: ["Quỹ khẩn cấp", "Mua xe"],
    addMoney: "Góp thêm",
    of: "trên",
  },
  faq: {
    title: "Câu hỏi thường gặp",
    items: [
      [
        "Tôi cần gì để mở tài khoản online?",
        "Căn cước công dân gắn chip, số điện thoại chính chủ và điện thoại có camera, NFC. Nếu điện thoại không có NFC, bạn có thể xác thực qua tài khoản VNeID mức 2.",
      ],
      [
        "Khi nào cần xác thực bằng khuôn mặt?",
        "Khi chuyển trên 10 triệu đồng mỗi lần hoặc tổng trên 20 triệu đồng mỗi ngày, theo quy định của Ngân hàng Nhà nước.",
      ],
      [
        "Chuyển tiền có mất phí không?",
        "Chuyển nhanh 24/7 trong và ngoài DAIVI qua ứng dụng và web được miễn phí. Các dịch vụ khác tính phí theo biểu phí công bố.",
      ],
      [
        "Nếu mất điện thoại tôi phải làm gì?",
        "Đăng nhập trên web để gỡ thiết bị và khóa tài khoản, hoặc liên hệ tổng đài để được hỗ trợ ngay.",
      ],
    ],
  },
  cta: {
    title: "Sẵn sàng mở tài khoản DAIVI?",
    btn: "Mở tài khoản trong 5 phút",
  },
  footer: {
    about: "Ngân hàng số an toàn, xác nhận giao dịch bằng khuôn mặt.",
    social: ["Email", "Hotline", "Địa chỉ"],
    cols: [
      {
        h: "Sản phẩm",
        links: ["Tài khoản", "Thẻ", "Tiết kiệm", "Thanh toán hóa đơn"],
      },
      {
        h: "Hỗ trợ",
        links: [
          "Câu hỏi thường gặp",
          "Liên hệ",
          "Tìm ATM và chi nhánh",
          "Mẹo bảo mật",
        ],
      },
      {
        h: "Pháp lý",
        links: [
          "Điều khoản sử dụng",
          "Chính sách bảo mật",
          "Biểu phí",
          "Quy định sinh trắc học",
        ],
      },
    ],
  },
  lookup: {
    aria: "Công cụ tra cứu",
    panel: "Tra cứu nhanh",
    tools: ["Lãi suất", "Tỷ giá", "ATM và chi nhánh"],
    rateTitle: "Tra cứu lãi suất",
    rateSub: "Tiền gửi online",
    chooseTerm: "Chọn kỳ hạn",
    rateCard: "Lãi suất gửi online",
    perYear: "/năm",
    hint: (m: number, x: string) =>
      `Gửi 100 triệu, kỳ hạn ${m} tháng, nhận khoảng ${x} triệu tiền lãi.`,
    toCalc: "Tính tiền lãi →",
    fxTitle: "Tra cứu tỷ giá",
    fxSub: "Ngoại tệ so với đồng Việt Nam",
    currency: "Ngoại tệ",
    chooseCur: "Chọn ngoại tệ",
    buy: "Ngân hàng mua",
    sell: "Ngân hàng bán",
    convert: "Quy đổi nhanh (theo giá mua)",
    qty: "Số lượng ngoại tệ",
    toTable: "Xem bảng tỷ giá →",
    atmTitle: "Tìm ATM và chi nhánh",
    atmSub: "Gần khu vực bạn chọn",
    province: "Tỉnh, thành phố",
    chooseProv: "Chọn tỉnh, thành phố",
    near: "điểm gần bạn",
    nearSub: "ATM mở 24/7, chi nhánh giờ hành chính",
    toMap: "Xem bản đồ →",
  },
  top: "Lên đầu trang",
  ai: {
    open: "Mở trợ lý AI",
    tip: "Hỏi DAIVI AI",
    drag: "Bấm để hỏi, kéo để dời chỗ, bấm đúp để về góc cũ",
    panel: "Trợ lý AI DAIVI",
    name: "DAIVI AI",
    online: "Trực tuyến",
    close: "Đóng trợ lý",
    hello:
      "Xin chào! Mình là DAIVI AI, trợ lý của DAIVI. Cần gì, hỏi mình nhé, 24/7!",
    quick: [
      [
        "Mở tài khoản cần gì?",
        "Bạn cần căn cước công dân gắn chip (điện thoại có NFC) hoặc tài khoản VNeID mức 2, cùng số điện thoại chính chủ. Mở tài khoản mất khoảng 5 phút.",
      ],
      [
        "Khi nào cần Face ID?",
        "Khi chuyển trên 10 triệu đồng mỗi lần hoặc tổng trên 20 triệu đồng mỗi ngày, theo quy định của Ngân hàng Nhà nước.",
      ],
      [
        "Mất điện thoại thì sao?",
        "Bấm Khóa khẩn cấp trên web hoặc gọi tổng đài 1900 xxxx. Bạn tự khóa thì tự mở lại trên app bằng khuôn mặt và OTP.",
      ],
    ],
    fallback:
      "Mình đã ghi nhận câu hỏi. Bạn có thể gọi tổng đài 1900 xxxx để được tư vấn chi tiết.",
    placeholder: "Nhập câu hỏi của bạn...",
    inputAria: "Nhập câu hỏi",
    send: "Gửi",
    note: "Trả lời tự động cho câu hỏi thường gặp. Cần hỗ trợ thêm, gọi 1900 xxxx.",
  },
  getApp: {
    title: "Tải ứng dụng DAIVI",
    sub: "Mở tài khoản, chuyển tiền và quản lý thẻ ngay trên điện thoại.",
    points: [
      "Đăng nhập bằng khuôn mặt hoặc vân tay",
      "Mở tài khoản bằng CCCD gắn chip hoặc VNeID",
      "Chuyển tiền 24/7, nhận thông báo biến động số dư",
    ],
    staffTitle: "DAIVI Nội bộ",
    staffSub: "Mở trên máy tính để đăng nhập.",
    qr: "Quét mã để tải ứng dụng",
    home: "Về trang chủ",
  },
  ui: appVi,
};

export default vi;

/** Kiểu Widen: kiểu của bộ chữ, chuỗi giữ kiểu string, hàm giữ nguyên chữ ký */
export type Widen<T> = T extends string
  ? string
  : T extends (...a: infer A) => infer R
    ? (...a: A) => R
    : T extends readonly (infer U)[]
      ? Widen<U>[]
      : { [K in keyof T]: Widen<T[K]> };
// Kiểu Dict: kiểu bộ chữ mà en.ts phải theo
export type Dict = Widen<typeof vi>;
