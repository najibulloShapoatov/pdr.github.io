

function getQuestions(questions) {
    let d = ``;

    let idx = 0;
    for (const question of questions) {
        idx++;
        d += `
    <div class="question mt-5 mb-5">
      <div class="title b mb-2" style="font-size: 22px;">
        <b>${idx}. ${question.text}</b>
      </div>
      ${getImage(question)}
      ${getAnswers(question)}
      ${getExplanation(question)}
    </div>
    <hr class="mb-3"/>
  `;
    }

    return d;
}


function getAnswers(question){
    let answers = ``;
    for (const answer of question.answers) {

        if (answer.id == question.rightAnswerId){
            answers += `
        <tr class="table-success">
            <td>
                <b><i class="bi bi-check2"></i></b>
                <b>${answer.text}</b>
            </td>
        </tr>
        `
        }else{
            answers += `
        <tr class="">
            <td>
                <i class="bi bi-x-lg"></i>
                <span>${answer.text}</span>
            </td>
        </tr>
        `
        }
    }
    return `
      <table class="table mt-2">
        <tbody>
            ${answers}
        </tbody>
       </table>
      `;
}

function getImage(question){
    if (!question.image || question.image == "" ){
        return ``;
    }
    return `<div class="image">
        <img src="${question.image}" alt="${question.image_alt}" />
      </div>`;
}

function decodeHtml(html) {
    var txt = document.createElement("textarea");
    txt.innerHTML = html;
    return txt.value;
}

function getExplanation(question){
    if (!question.expert_comment || question.expert_comment == ""){
        return ``;
    }
    return `
      <div class="accordion" id="accordionExample" style="font-size: 12px;">
  <div class="accordion-item">
    <h2 class="accordion-header">
      <button class="accordion-button" type="button" data-bs-toggle="collapse" data-bs-target="#collapseOne" aria-expanded="false" aria-controls="collapseOne">
        Explanation
      </button>
    </h2>
    <div id="collapseOne" class="accordion-collapse collapse" data-bs-parent="#accordionExample">
      <div class="accordion-body" style="font-size: 12px;">
        ${decodeHtml(question.expert_comment)}
      </div>
    </div>
  </div>
</div>
      `
}


function getNavbarLinks(sections){
    let nLinks = ``
    for (const section of sections) {
        nLinks += `
        <li><a class="dropdown-item" href="#section_${section.id}">${section.title}</a></li>
        `
    }
    return nLinks;
}


document.addEventListener('DOMContentLoaded',(e)=>{
    let d = ``
    let qCount = 0;
    for (const section of sections) {
        qCount += section.questions.length;
        d += `
        <div id="section_${section.id}" title="${section.title}">
            <div class="text-center pt-5">
                <h1>${section.title}</h1>
            </div>
            <div>
                ${getQuestions(section.questions)}
            </div>
            <hr/>
            <hr/>
            <hr/>
            <hr/>
            <hr/>
            <hr/>
            <hr/>
        </div>
        `
    }
    document.getElementById("questions").innerHTML = d;
    document.getElementById("navbar-menu-items").innerHTML = getNavbarLinks(sections);
    document.getElementById("data-info").innerHTML = `<div>Section count: ${sections.length}, question count: ${qCount} </div>`;
})